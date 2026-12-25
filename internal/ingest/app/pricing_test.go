package app_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/ingest/app"
	"github.com/arkadiuss/openfief/internal/jurisdiction/pl"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// heldBook holds fixed holdings per account, or fails with err.
type heldBook struct {
	holdings map[ledger.AccountID][]ledger.Instrument
	ended    map[ledger.AccountID][]ledger.EndedHolding
	err      error
	asked    kernel.Date
}

func (h *heldBook) Accounts(context.Context) ([]ledger.Account, error) {
	if h.err != nil {
		return nil, h.err
	}
	return []ledger.Account{{ID: "acc-1"}, {ID: "acc-2"}}, nil
}

func (h *heldBook) HoldingsOn(_ context.Context, account ledger.AccountID, on kernel.Date) ([]ledger.Holding, error) {
	h.asked = on
	out := make([]ledger.Holding, 0, len(h.holdings[account]))
	for _, in := range h.holdings[account] {
		out = append(out, ledger.Holding{Account: account, Instrument: in, Date: on, Quantity: kernel.NewQuantity(kernel.NewDecimal(1, 0))})
	}
	return out, nil
}

func (h *heldBook) EndedHoldingsOn(_ context.Context, account ledger.AccountID, _ kernel.Date) ([]ledger.EndedHolding, error) {
	return h.ended[account], nil
}

// closesOn are the days instruments have a close stored of, by symbol, or err.
type closesOn struct {
	days map[string]kernel.Date
	err  error
}

func (c closesOn) HasCloseBetween(_ context.Context, in ledger.Instrument, from, to kernel.Date) (bool, error) {
	d, ok := c.days[in.Symbol]
	return ok && !d.Before(from) && !d.After(to), c.err
}

// bondISINs are the ISINs with stored bond terms.
type bondISINs map[string]bool

func (b bondISINs) BondTerms(_ context.Context, isin ledger.ISIN) (pl.Terms, bool, error) {
	return pl.Terms{}, b[isin.String()], nil
}

// modelTargets is a model portfolio's targets, or err.
type modelTargets struct {
	instruments []ledger.Instrument
	indices     []string
	err         error
}

func (m modelTargets) MarketDataTargets(context.Context) ([]ledger.Instrument, []string, error) {
	return m.instruments, m.indices, m.err
}

// pricingInstrument is a synthetic instrument.
func pricingInstrument(t *testing.T, isin, symbol string) ledger.Instrument {
	t.Helper()
	i, err := ledger.ParseISIN(isin)
	if err != nil {
		t.Fatalf("ParseISIN(%q): %v", isin, err)
	}
	return ledger.Instrument{ISIN: i, Symbol: symbol}
}

func TestPricingScope(t *testing.T) {
	t.Parallel()
	etf := pricingInstrument(t, "IETEST000026", "TSTB")
	stock := pricingInstrument(t, "XX00000SYNT3", "SYNT")
	bond := pricingInstrument(t, "PL0000000006", "EDO0536")
	tests := []struct {
		name    string
		model   app.ModelTargets
		holdErr error
		want    ingest.MarketDataScope
		wantErr error
	}{
		{name: "held instruments, each once, bonds left out", want: ingest.MarketDataScope{Instruments: []ledger.Instrument{etf, stock}}},
		{
			name:  "with the model portfolio's targets",
			model: modelTargets{instruments: []ledger.Instrument{stock}, indices: []string{"FAKE20"}},
			want:  ingest.MarketDataScope{Instruments: []ledger.Instrument{etf, stock}, Indices: []string{"FAKE20"}},
		},
		{name: "holdings fail", holdErr: errStore, wantErr: errStore},
		{name: "the model fails", model: modelTargets{err: errStore}, wantErr: errStore},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			book := &heldBook{err: tt.holdErr, holdings: map[ledger.AccountID][]ledger.Instrument{
				"acc-1": {stock, bond}, "acc-2": {etf, stock},
			}}
			p := &app.PricingScope{Holdings: book, Bonds: bondISINs{"PL0000000006": true}, Closes: closesOn{}, Model: tt.model, Today: func() kernel.Date { return march2(t) }}
			got, err := p.MarketDataScope(t.Context())
			if diff := cmp.Diff(tt.wantErr, err, cmpopts.EquateErrors()); diff != "" {
				t.Fatalf("MarketDataScope error (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tt.want, got, cmp.Comparer(func(x, y ledger.ISIN) bool { return x.Equal(y) })); diff != "" {
				t.Errorf("MarketDataScope (-want +got):\n%s", diff)
			}
			if tt.wantErr == nil && !book.asked.Equal(march2(t)) {
				t.Errorf("holdings asked on %s, want today", book.asked)
			}
		})
	}
}

// TestPricingScopeAfterASale checks how long what is no longer held is still asked for: until
// a close from after its last day is stored, also when it was bought and sold on one day,
// and for ten days at most.
func TestPricingScopeAfterASale(t *testing.T) {
	t.Parallel()
	stock := pricingInstrument(t, "XX00000SYNT3", "SYNT")
	bond := pricingInstrument(t, "PL0000000006", "EDO0536")
	today := march2(t)
	for _, tt := range []struct {
		name string
		sold ledger.Instrument
		// ago is how many days before today its last day was, and closed how many days
		// before today its newest close is of; -1 for none.
		ago, closed int
		closesErr   error
		want        bool
	}{
		{name: "sold today", sold: stock, ago: 0, closed: 1, want: true},
		{name: "sold today, with a close of today", sold: stock, ago: 0, closed: 0, want: true},
		{name: "only a close of its last day", sold: stock, ago: 3, closed: 3, want: true},
		{name: "a close from after its last day", sold: stock, ago: 3, closed: 2},
		{name: "never priced", sold: stock, ago: 10, closed: -1, want: true},
		{name: "never priced, for more than ten days", sold: stock, ago: 11, closed: -1},
		{name: "a treasury bond", sold: bond, ago: 1, closed: -1},
		{name: "the closes fail", sold: stock, ago: 1, closesErr: errStore},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			closes := closesOn{days: map[string]kernel.Date{}, err: tt.closesErr}
			if tt.closed >= 0 {
				closes.days[tt.sold.Symbol] = today.AddDays(-tt.closed)
			}
			p := &app.PricingScope{
				Holdings: &heldBook{ended: map[ledger.AccountID][]ledger.EndedHolding{"acc-2": {{Instrument: tt.sold, Last: today.AddDays(-tt.ago)}}}},
				Bonds:    bondISINs{"PL0000000006": true}, Closes: closes, Today: func() kernel.Date { return today },
			}
			got, err := p.MarketDataScope(t.Context())
			if diff := cmp.Diff(tt.closesErr, err, cmpopts.EquateErrors()); diff != "" {
				t.Fatalf("error (-want +got):\n%s", diff)
			}
			if asked := len(got.Instruments) == 1 && got.Instruments[0] == tt.sold && got.FiefOnly == nil; asked != tt.want {
				t.Errorf("scope %+v, want it asked for: %v", got, tt.want)
			}
		})
	}
}

// tradable is what fiefs may trade, or err.
type tradable struct {
	instruments []ledger.Instrument
	err         error
}

func (l tradable) TradableInstruments(context.Context) ([]ledger.Instrument, error) {
	return l.instruments, l.err
}

// TestPricingScopeWithFiefs checks that what fiefs may trade is only in the scope for a
// connector that may be told it: with the ones only a fief may trade marked, bonds left
// out, and never read for the others (D-93, D-123).
func TestPricingScopeWithFiefs(t *testing.T) {
	t.Parallel()
	held := pricingInstrument(t, "IETEST000026", "TSTB")
	fief := pricingInstrument(t, "XX00000SYNT3", "SYNT")
	bond := pricingInstrument(t, "PL0000000006", "EDO0536")
	scope := func(fiefs app.FiefInstruments) *app.PricingScope {
		return &app.PricingScope{
			Holdings: &heldBook{holdings: map[ledger.AccountID][]ledger.Instrument{"acc-1": {held}}}, Bonds: bondISINs{"PL0000000006": true},
			Closes: closesOn{}, Fiefs: fiefs, Today: func() kernel.Date { return march2(t) },
		}
	}
	isins := cmp.Comparer(func(x, y ledger.ISIN) bool { return x.Equal(y) })
	alone := ingest.MarketDataScope{Instruments: []ledger.Instrument{held}}
	with := ingest.MarketDataScope{Instruments: []ledger.Instrument{held, fief}, FiefOnly: []ledger.ISIN{fief.ISIN}}
	for _, tt := range []struct {
		name  string
		fiefs app.FiefInstruments
		want  ingest.MarketDataScope
	}{
		{name: "one held, one not and a bond", fiefs: tradable{instruments: []ledger.Instrument{bond, held, fief}}, want: with},
		{name: "no fief", fiefs: tradable{}, want: alone},
		{name: "no fiefs at all", want: alone},
	} {
		got, err := scope(tt.fiefs).MarketDataScopeWithFiefs(t.Context())
		if diff := cmp.Diff(tt.want, got, isins); diff != "" || err != nil {
			t.Errorf("%s: %v (-want +got):\n%s", tt.name, err, diff)
		}
	}
	failing := scope(tradable{err: errStore})
	if got, err := failing.MarketDataScope(t.Context()); err != nil || !cmp.Equal(alone, got, isins) {
		t.Errorf("for a connector that isn't told: %+v, %v; want what is held, without reading the fiefs", got, err)
	}
	if _, err := failing.MarketDataScopeWithFiefs(t.Context()); !errors.Is(err, errStore) {
		t.Errorf("the fiefs can't be read: %v, want the store's error", err)
	}
}
