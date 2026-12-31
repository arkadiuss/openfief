package fiefs_test

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// staleQuote is a quote too old to price anything.
func staleQuote(t *testing.T, price string) fiefs.Quote {
	t.Helper()
	q := quote(t, price)
	q.Basis, q.AgeTradingDays = fiefs.QuoteLastClose, 6
	return q
}

// TestPreviewSale checks what a sell-all would do with each holding: the percentage below its quote,
// and nothing for one whose only price is too old.
func TestPreviewSale(t *testing.T) {
	t.Parallel()
	f := then(t)(holdingTwo(t).Suspend(fiefs.SuspensionKill))
	quotes := map[ledger.Instrument]fiefs.Quote{testa(t): quote(t, "10"), testb(t): staleQuote(t, "18")}
	got, err := f.PreviewSale(quotes, percent(3))
	if err != nil || len(got) != 2 {
		t.Fatalf("PreviewSale = %v, %v; want both holdings", got, err)
	}
	if a := got[0]; a.Instrument != testa(t) || !a.Priced() || !a.Units.Equal(f.Budget.Units(testa(t))) {
		t.Errorf("the holding with a quote = %+v, want it whole and priced", a)
	}
	equalMoney(t, "its lowest price", got[0].Limit, pln(t, "9.7"))
	if b := got[1]; b.Instrument != testb(t) || b.Priced() || !b.Limit.IsZero() {
		t.Errorf("the holding with a price too old = %+v, want it without one", b)
	}
}

// TestPreviewSaysWhatIsOnSale checks that units another sale reserved aren't sold again, and are said
// to be on sale.
func TestPreviewSaysWhatIsOnSale(t *testing.T) {
	t.Parallel()
	f := then(t)(holdingTwo(t).Suspend(fiefs.SuspensionKill))
	quotes := map[ledger.Instrument]fiefs.Quote{testa(t): quote(t, "10"), testb(t): staleQuote(t, "18")}
	selling, _, _, err := f.SellAll(&fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-2", BelowPercent: percent(3), Quotes: quotes}, minFee())
	if err != nil {
		t.Fatal(err)
	}
	got, err := selling.PreviewSale(quotes, percent(3))
	if err != nil || len(got) != 2 {
		t.Fatalf("with the first on sale, PreviewSale = %v, %v; want both", got, err)
	}
	if a := got[0]; a.Units.Sign() != 0 || a.Priced() || !a.OnSale.Equal(f.Budget.Units(testa(t))) {
		t.Errorf("the one on sale = %+v, want all of it on sale and none to sell", a)
	}
	if b := got[1]; b.OnSale.Sign() != 0 || !b.Units.Equal(f.Budget.Units(testb(t))) {
		t.Errorf("the other = %+v, want all of it to sell", b)
	}
}

// TestPreviewOfNoSale checks that a preview is refused for a fief that isn't stopped and for a
// percentage no sale takes.
func TestPreviewOfNoSale(t *testing.T) {
	t.Parallel()
	active := holdingTwo(t)
	stopped := then(t)(active.Suspend(fiefs.SuspensionKill))
	quotes := map[ledger.Instrument]fiefs.Quote{testa(t): quote(t, "10")}
	if _, err := active.PreviewSale(quotes, percent(3)); !errors.Is(err, fiefs.ErrNotActive) {
		t.Errorf("of a fief that trades: %v, want ErrNotActive", err)
	}
	if _, err := stopped.PreviewSale(quotes, percent(100)); !errors.Is(err, fiefs.ErrInvalidAmount) {
		t.Errorf("at 100%% below: %v, want ErrInvalidAmount", err)
	}
}

// TestPriceShown checks that a sale is of exactly what the owner was shown (D-266, D-271): other units,
// a holding more or less, or a quote for one they priced themselves refuse it, while another quote
// doesn't, nor a quote that is gone. A holding shown as left stays unsold though it has a quote by now.
func TestPriceShown(t *testing.T) {
	t.Parallel()
	f := then(t)(holdingTwo(t).Suspend(fiefs.SuspensionKill))
	a := fiefs.ShownHolding{Instrument: testa(t), Units: f.Budget.Units(testa(t)), Pricing: fiefs.SaleAtPercent}
	b := fiefs.ShownHolding{Instrument: testb(t), Units: f.Budget.Units(testb(t)), Pricing: fiefs.SaleLeft}
	priced := b
	priced.Pricing, priced.Price = fiefs.SaleAtPrice, pln(t, "17")
	fewer := a
	fewer.Units = a.Units.Sub(kernel.NewQuantity(kernel.NewDecimal(1, 0)))
	other := a
	other.Instrument.Symbol = "TESTC"
	odd := priced
	odd.Pricing = fiefs.SaleAtPercent
	unpriced := b
	unpriced.Pricing = fiefs.SaleAtPrice
	unknown := a
	unknown.Pricing = "at best"
	qa, qb, old := quote(t, "9.40"), quote(t, "18"), staleQuote(t, "18")
	for name, tt := range map[string]struct {
		shown []fiefs.ShownHolding
		a, b  *fiefs.Quote
		// sold are the limit prices of what it sells, by the holding.
		sold []string
		left int
		want error
	}{
		"at another quote than shown":        {shown: []fiefs.ShownHolding{a, b}, a: &qa, b: &old, sold: []string{"9.118"}, left: 1},
		"with a price of the owner's":        {shown: []fiefs.ShownHolding{a, priced}, a: &qa, b: &old, sold: []string{"9.118", "17"}},
		"in another order":                   {shown: []fiefs.ShownHolding{priced, a}, a: &qa, sold: []string{"9.118", "17"}},
		"the quote is gone":                  {shown: []fiefs.ShownHolding{a, priced}, sold: []string{"17"}, left: 1},
		"one left has a quote by now":        {shown: []fiefs.ShownHolding{a, b}, a: &qa, b: &qb, sold: []string{"9.118"}, left: 1},
		"one the owner priced has a quote":   {shown: []fiefs.ShownHolding{a, priced}, a: &qa, b: &qb, want: fiefs.ErrSaleChanged},
		"fewer units":                        {shown: []fiefs.ShownHolding{fewer, b}, a: &qa, want: fiefs.ErrSaleChanged},
		"a holding that wasn't shown":        {shown: []fiefs.ShownHolding{a}, a: &qa, want: fiefs.ErrSaleChanged},
		"a holding it hasn't":                {shown: []fiefs.ShownHolding{a, b, other}, a: &qa, want: fiefs.ErrSaleChanged},
		"a holding twice":                    {shown: []fiefs.ShownHolding{a, a, b}, a: &qa, want: fiefs.ErrSaleChanged},
		"nothing":                            {a: &qa, want: fiefs.ErrSaleChanged},
		"a price beside the percentage":      {shown: []fiefs.ShownHolding{a, odd}, a: &qa, want: fiefs.ErrInvalidAmount},
		"the owner's price that isn't there": {shown: []fiefs.ShownHolding{a, unpriced}, a: &qa, want: fiefs.ErrInvalidAmount},
		"priced in no known way":             {shown: []fiefs.ShownHolding{unknown, b}, a: &qa, want: fiefs.ErrInvalidAmount},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := fiefs.SellAllRequest{ID: "sa-1", Approval: "passkey-2", BelowPercent: percent(3), Quotes: map[ledger.Instrument]fiefs.Quote{}}
			for in, q := range map[ledger.Instrument]*fiefs.Quote{testa(t): tt.a, testb(t): tt.b} {
				if q != nil {
					r.Quotes[in] = *q
				}
			}
			priced, err := f.PriceShown(&r, tt.shown)
			if !errors.Is(err, tt.want) {
				t.Fatalf("PriceShown: %v, want %v", err, tt.want)
			}
			if err == nil {
				soldAt(t, f, &priced, tt.sold, tt.left)
			}
		})
	}
}

// soldAt checks the limit prices at which the fief sells, and how many holdings it leaves.
func soldAt(t *testing.T, f *fiefs.Fief, r *fiefs.SellAllRequest, limits []string, left int) {
	t.Helper()
	_, exits, unpriced, err := f.SellAll(r, minFee())
	if err != nil || len(exits) != len(limits) || len(unpriced) != left {
		t.Fatalf("SellAll = %v, %v, %v; want %d sold and %d left", exits, unpriced, err, len(limits), left)
	}
	for i := range exits {
		equalMoney(t, "the limit", exits[i].Limit, pln(t, limits[i]))
	}
}
