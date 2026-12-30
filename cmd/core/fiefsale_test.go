package main

import (
	stdcmp "cmp"
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// quotesOf has the market data of some instruments alone.
type quotesOf struct {
	*ledgerSources

	has []ledger.Instrument
	// asked, if set, is called for each question.
	asked func()
}

func (q *quotesOf) Market(ctx context.Context, in ledger.Instrument) (executionapp.Market, error) {
	if q.asked != nil {
		q.asked()
	}
	if !slices.Contains(q.has, in) {
		return executionapp.Market{}, errSourceDown
	}
	return q.ledgerSources.Market(ctx, in)
}

// saleFixture is a suspended fief-1 that holds 2 units of each of two instruments.
type saleFixture struct {
	*ledgerFixture

	ins    []ledger.Instrument
	quotes *quotesOf
	sales  *executionapp.BudgetLedger
}

func newSaleFixture(t *testing.T) *saleFixture {
	t.Helper()
	f := &saleFixture{ledgerFixture: newLedgerFixture(t)}
	ins, err := brokertest.Instruments(2)
	noErr(t, "the instruments", err)
	f.sources.params[execution.RuleAllowList][execution.ParamInstruments] = ins[0].String() + "," + ins[1].String()
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	for i, in := range ins {
		f.in = in
		f.buy(t, "fief-1", []string{"buy-1", "buy-2"}[i], 2)
	}
	_, err = f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionDrawdownLimit)
	noErr(t, "suspending", err)
	f.ins, f.quotes = ins, &quotesOf{ledgerSources: f.sources, has: ins}
	f.sales = executionapp.New(f.store, executionpg.New(joined(f.pool)), f.quotes, f.fiefs, f.sources, f.outbox)
	return f
}

// signedSale is a sale, 3% below the quotes, of everything the fiefs have free to sell now, as if the
// owner had signed it: nothing here verifies the signature, which is made up.
func (f *ledgerFixture) signedSale(t *testing.T, of ...fiefs.ID) *executionapp.SignedSale {
	t.Helper()
	out := &executionapp.SignedSale{BelowPercent: fiefs.DefaultSalePercent(), Signature: madeUpSignature()}
	for _, id := range of {
		r := f.get(t, id)
		seen := map[ledger.Instrument]bool{}
		for i := range r.Lots {
			in := r.Lots[i].Instrument
			if free := r.Fief.Budget.FreeUnits(in); !seen[in] && free.Sign() > 0 {
				seen[in] = true
				out.Holdings = append(out.Holdings, executionapp.SignedHolding{Fief: id, ShownHolding: fiefs.ShownHolding{Instrument: in, Units: free, Pricing: fiefs.SaleAtPercent}})
			}
		}
	}
	return out
}

// TestSaleLeavesWhatHasNoPriceToTheOwner has the quote of one of two holdings: the other
// one waits, the same signature again changes nothing, and another with the price the owner
// gave sells it (D-266, D-271).
func TestSaleLeavesWhatHasNoPriceToTheOwner(t *testing.T) {
	t.Parallel()
	f := newSaleFixture(t)
	f.quotes.has = nil
	first := f.signedSale(t, "fief-1")
	before := f.everything(t)
	got, err := f.sales.SellAll(t.Context(), "fief-1", first)
	noErr(t, "selling with no quote", err)
	if len(got.Unpriced) != 2 || len(got.Intents) != 0 || f.everything(t) != before {
		t.Fatalf("with no quote %d are sold and %d unpriced, want none, two and nothing stored", len(got.Intents), len(got.Unpriced))
	}
	f.quotes.has = f.ins[:1]
	got, err = f.sales.SellAll(t.Context(), "fief-1", first)
	noErr(t, "selling", err)
	f.wantSale(t, &got, f.ins[0], "97")
	if want := []fiefs.Unpriced{{Instrument: f.ins[1], Units: quantity(2)}}; !cmp.Equal(want, got.Unpriced) || got.Repeated {
		t.Errorf("unpriced are %v (repeated: %t), want %v", got.Unpriced, got.Repeated, want)
	}
	if by := one[string](t, f.ledgerFixture, "SELECT concat(args->'event'->>'Session', '/', args->'event'->>'Approval') FROM river.river_job WHERE args->'event'->>'Intent' = $1", string(got.Intents[0].ID)); by != string(first.Signature.Session)+"/" {
		t.Errorf("the sale's event names the session and the approval %q, want the owner's session alone", by)
	}
	f.wantStored(t, got.Intents[0].ID, first)

	before = f.everything(t)
	f.quotes.has = f.ins
	again, err := f.sales.SellAll(t.Context(), "fief-1", first)
	noErr(t, "selling again", err)
	if !again.Repeated || !cmp.Equal(got.Intents, again.Intents) || f.everything(t) != before {
		t.Errorf("the same approval again sold %v (repeated: %t), want what it did and nothing stored", again.Intents, again.Repeated)
	}
	f.quotes.has = nil
	second := f.signedSale(t, "fief-1")
	second.Holdings[0].Pricing, second.Holdings[0].Price = fiefs.SaleAtPrice, zloty(t, "88")
	got, err = f.sales.SellAll(t.Context(), "fief-1", second)
	noErr(t, "selling at the owner's price", err)
	f.wantSale(t, &got, f.ins[1], "88")
}

// wantSale checks that got sells the 2 units of in at limit PLN, and routed them.
func (f *saleFixture) wantSale(t *testing.T, got *executionapp.Sold, in ledger.Instrument, limit string) {
	t.Helper()
	if len(got.Intents) != 1 {
		t.Fatalf("%d sales, want one", len(got.Intents))
	}
	i := got.Intents[0]
	stored := f.state(t, string(i.ID))
	if i.Instrument != in || !i.Quantity.Equal(quantity(2)) || !i.Limit.Equal(zloty(t, limit)) || i.Route != execution.RouteBroker || stored != "routed" {
		t.Errorf("the sale is %+v, stored as %s; want 2 units of %s at %s, routed", i, stored, in, limit)
	}
}

// wantStored checks that the sale is kept with its signature as it was signed (D-271).
func (f *saleFixture) wantStored(t *testing.T, id execution.IntentID, want *executionapp.SignedSale) {
	t.Helper()
	got, err := executionpg.New(joined(f.pool)).SignedSale(t.Context(), id)
	noErr(t, "reading the signed sale", err)
	if diff := cmp.Diff(*want, got); diff != "" {
		t.Errorf("the stored sale (-signed +stored):\n%s", diff)
	}
}

// TestRefusedSaleStoresNothing refuses one with no signature, of a fief that trades, while
// the audit log is down, with fees that can't be read, on quotes that grew old, and of
// other units than the owner was shown.
func TestRefusedSaleStoresNothing(t *testing.T) {
	t.Parallel()
	f := newSaleFixture(t)
	f.in = f.ins[0]
	f.open(t, "fief-2", "1000", fiefs.ModeAutotrade)
	signed := func(change func(*executionapp.SignedSale)) *executionapp.SignedSale {
		s := f.signedSale(t, "fief-1")
		change(s)
		return s
	}
	whole := signed(func(*executionapp.SignedSale) {})
	for _, tt := range []struct {
		name string
		fief fiefs.ID
		sale *executionapp.SignedSale
		set  func()
		want error
	}{
		{name: "no signature", want: executionapp.ErrSaleUnsigned},
		{name: "a signature without the session", sale: signed(func(s *executionapp.SignedSale) { s.Signature.Session = "" }), want: executionapp.ErrSaleUnsigned},
		{name: "a fief that trades", fief: "fief-2", sale: signed(func(*executionapp.SignedSale) {}), want: fiefs.ErrNotActive},
		{name: "nothing below the quote", sale: signed(func(s *executionapp.SignedSale) { s.BelowPercent = kernel.Decimal{} }), want: fiefs.ErrInvalidAmount},
		{name: "fewer units than it holds", sale: signed(func(s *executionapp.SignedSale) { s.Holdings[0].Units = quantity(1) }), want: fiefs.ErrSaleChanged},
		{name: "one of its two holdings", sale: signed(func(s *executionapp.SignedSale) { s.Holdings = s.Holdings[:1] }), want: fiefs.ErrSaleChanged},
		{name: "a price for one with a quote", sale: signed(func(s *executionapp.SignedSale) {
			s.Holdings[0].Pricing, s.Holdings[0].Price = fiefs.SaleAtPrice, zloty(t, "88")
		}), want: fiefs.ErrSaleChanged},
		{name: "no audit log", sale: whole, set: func() { f.sources.down = "audit" }, want: executionapp.ErrUnavailable},
		{name: "no fees", sale: whole, set: func() { f.sources.down = "fees" }, want: executionapp.ErrUnavailable},
		{name: "old quotes", sale: whole, set: func() { f.quotes.asked = func() { f.at = f.at.Add(6 * time.Second) } }, want: executionapp.ErrUnavailable},
	} {
		f.sources.down, f.quotes.asked = "", nil
		before := f.everything(t)
		if tt.set != nil {
			tt.set()
		}
		if got, err := f.sales.SellAll(t.Context(), stdcmp.Or(tt.fief, "fief-1"), tt.sale); !errors.Is(err, tt.want) || len(got.Intents) != 0 {
			t.Errorf("%s: %v with %d sales, want %v and none", tt.name, err, len(got.Intents), tt.want)
		}
		if diff := cmp.Diff(before, f.everything(t)); diff != "" {
			t.Errorf("%s stored something (-before +after):\n%s", tt.name, diff)
		}
	}
}

// TestSaleOfWhatCameMeanwhile has a late fill bring the fief an instrument it didn't hold
// when the owner signed: the sale is refused, and the next one sells both.
func TestSaleOfWhatCameMeanwhile(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	ins, err := brokertest.Instruments(2)
	noErr(t, "the instruments", err)
	f.sources.params[execution.RuleAllowList][execution.ParamInstruments] = ins[0].String() + "," + ins[1].String()
	f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	f.buy(t, "fief-1", "buy-1", 2)
	f.in = ins[1]
	late := f.place(t, "fief-1", "buy-2", execution.SideBuy, 2)
	_, err = f.ledger.Suspend(t.Context(), "fief-1", fiefs.SuspensionDrawdownLimit)
	noErr(t, "suspending", err)
	var once sync.Once
	f.sources.onMarket = func() {
		once.Do(func() {
			_, bad := f.fill(t, late, f.fillOf(t, "exec-late", 2))
			noErr(t, "the late fill", bad)
		})
	}
	if _, err = f.ledger.SellAll(t.Context(), "fief-1", f.signedSale(t, "fief-1")); !errors.Is(err, fiefs.ErrSaleChanged) {
		t.Errorf("selling: %v, want ErrSaleChanged", err)
	}
	f.sellAll(t, 2)
}

// TestSaleWithoutAConnectionAwaitsTheOwner sells on an account that the owner trades by
// hand (D-271).
func TestSaleWithoutAConnectionAwaitsTheOwner(t *testing.T) {
	t.Parallel()
	f := newSaleFixture(t)
	f.sources.accounts[0].Connection = fiefs.ConnectionNone
	got, err := f.sales.SellAll(t.Context(), "fief-1", f.signedSale(t, "fief-1"))
	noErr(t, "selling", err)
	if len(got.Intents) != 2 || len(got.Sales) != 0 {
		t.Fatalf("%d sales and %d orders of them, want two and none", len(got.Intents), len(got.Sales))
	}
	for i := range got.Intents {
		if s := f.state(t, string(got.Intents[i].ID)); s != "awaiting_approval" {
			t.Errorf("the sale is %s, want it to await the owner", s)
		}
	}
}

// TestOneSignatureSellsOnce makes the same signed sale eight times at once, and two others with
// it: every unit is sold once, and the others find the fief changed.
func TestOneSignatureSellsOnce(t *testing.T) {
	t.Parallel()
	f := newSaleFixture(t)
	same := f.signedSale(t, "fief-1")
	var wg sync.WaitGroup
	for i := range 10 {
		sale := same
		if i >= 8 {
			sale = f.signedSale(t, "fief-1")
		}
		wg.Go(func() {
			if _, err := f.sales.SellAll(t.Context(), "fief-1", sale); err != nil && !errors.Is(err, fiefs.ErrSaleChanged) {
				t.Errorf("selling: %v", err)
			}
		})
	}
	wg.Wait()
	if got := one[string](t, f.ledgerFixture, "SELECT concat(count(*), ' ', count(DISTINCT sale_id), ' ', sum(units)::int) FROM execution.owner_sale JOIN execution.intent USING (intent_id)"); got != "2 1 4" {
		t.Errorf("sales, signatures and units are %s, want 2 1 4", got)
	}
}
