package main

import (
	"errors"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// The owner cancels a sale of their own as an action apart from a kill, also while the
// kill stands.

// wantSaleEnded checks that the sale of fief-1's 10 units ended with some sold: nothing is
// open at the broker, the fief has the rest, and nothing of it is reserved for a sale.
func (f *gatewayFixture) wantSaleEnded(t *testing.T, id execution.IntentID, sold int64, ends string) {
	t.Helper()
	f.want(t, string(id), ends)
	if open := f.openSale(); open != "" {
		t.Errorf("the broker still has the sale %s open", open)
	}
	r := f.get(t, "fief-1")
	if got := r.Fief.Budget.Holdings()[f.in]; !got.Equal(quantity(10 - sold)) {
		t.Errorf("the fief holds %s units, want %d", got, 10-sold)
	}
	if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM fiefs.reservation WHERE fief_id = 'fief-1' AND released_at IS NULL"); n != 0 {
		t.Errorf("%d reservations of the fief's are open, want none", n)
	}
}

// saleID returns the ID of the owner's sale.
func (f *gatewayFixture) saleID(t *testing.T) execution.IntentID {
	t.Helper()
	return execution.IntentID(one[string](t, f.ledgerFixture, "SELECT intent_id FROM execution.intent WHERE origin = 'sell_all'"))
}

// TestOwnerCancelsASaleUnderAKill has the owner cancel the sale that a kill lists, with no
// attempt at its order, with one unanswered, open and filled in part: what is unsold stays
// with the fief, the kill stands as before, and nothing is sold afterwards.
func TestOwnerCancelsASaleUnderAKill(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		sell func(*testing.T, *gatewayFixture)
		sold int64
		ends string
	}{
		"confirmed": {ends: "released cancelled 0", sell: func(t *testing.T, f *gatewayFixture) {
			t.Helper()
			noErr(t, "selling", f.sellAll(t))
		}},
		"on its way": {ends: "released cancelled 0", sell: func(t *testing.T, f *gatewayFixture) {
			t.Helper()
			noErr(t, "selling", f.sellAll(t))
			f.conn.FaultNext(brokertest.DelayRequest)
			if err := f.gateway.PlaceOrders(t.Context()); !errors.Is(err, brokertest.ErrLost) {
				t.Fatalf("placing: %v, want the lost answer", err)
			}
		}},
		"open": {ends: "released cancelled 0", sell: func(t *testing.T, f *gatewayFixture) { t.Helper(); f.saleOpen(t) }},
		"filled in part": {sold: 4, ends: "routed committed 4", sell: func(t *testing.T, f *gatewayFixture) {
			t.Helper()
			f.saleOpen(t)
			f.brokerFills(t, f.openSale(), 4)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.halted(t)
			tt.sell(t, f)
			out, err := f.killedAll(t)
			noErr(t, "killing", err)
			if len(out.Sales) != 1 {
				t.Fatalf("the kill lists the sales %+v, want one", out.Sales)
			}
			for range 2 {
				noErr(t, "cancelling the sale", f.gateway.CancelSale(t.Context(), &out.Sales[0], ownerSessionID))
				f.conn.Land()
				f.clock.pass(past)
				f.run(t)
				f.run(t)
			}
			f.wantSaleEnded(t, f.saleID(t), tt.sold, tt.ends)
			f.wantFief(t, "fief-2", fiefs.StateSuspended, fiefs.SuspensionKill)
			if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM fiefs.kill k WHERE NOT EXISTS (SELECT 1 FROM fiefs.kill_clear c WHERE c.kill_id = k.kill_id)"); n != 1 {
				t.Errorf("%d kills stand, want the one", n)
			}
		})
	}
}

// TestOwnerCancelsASaleOnlyTheBrokerLists has the owner cancel a sale that a kill lists by
// its account and reference alone, as one the ledger couldn't list.
func TestOwnerCancelsASaleOnlyTheBrokerLists(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.halted(t)
	f.saleOpen(t)
	out, err := f.killedAll(t)
	noErr(t, "killing", err)
	if len(out.Sales) != 1 {
		t.Fatalf("the kill lists the sales %+v, want one", out.Sales)
	}
	s := &executionapp.OpenSale{OpenOrder: executionapp.OpenOrder{Account: out.Sales[0].Account}, Ref: out.Sales[0].Ref}
	f.conn.FaultNextCancel(brokertest.LoseRequest)
	if err := f.gateway.CancelSale(t.Context(), s, ownerSessionID); !errors.Is(err, brokertest.ErrLost) {
		t.Errorf("cancelling with the request lost: %v, want ErrLost", err)
	}
	f.run(t) // asks again
	f.run(t)
	f.wantSaleEnded(t, f.saleID(t), 0, "released cancelled 0")
}

// TestCancelOfASaleNobodyStoredNamesTheOrder has the owner cancel a sale that only the broker
// knows of, as after a restore of an older database: the entry names the order by its
// reference, and its account.
func TestCancelOfASaleNobodyStoredNamesTheOrder(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	lost := execution.NewSaleRef("agent-9", "sleeve-9", "fief-9", "sale-9")
	s := &executionapp.OpenSale{OpenOrder: executionapp.OpenOrder{Account: gatewayAccount}, Ref: lost}
	noErr(t, "cancelling the sale", f.gateway.CancelSale(t.Context(), s, ownerSessionID))
	got := one[string](t, f.ledgerFixture, `
		SELECT string_agg(r->>'kind' || '=' || (r->>'id'), ' ' ORDER BY r->>'kind')
		FROM river.river_job, jsonb_array_elements(args->'refs') r WHERE args->>'action' = 'order_changed'`)
	if want := "account=" + string(gatewayAccount) + " cause=cancel change=cancel_requested order=" + string(lost); got != want {
		t.Errorf("the entry names %q, want %q", got, want)
	}
}

// TestOwnerCancelsNoAgentsOrderAsASale refuses an agent's order named as a sale, by its
// intent and by its reference, and leaves it open.
func TestOwnerCancelsNoAgentsOrderAsASale(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.trading(t, "fief-1")
	f.placed(t, "buy-1", execution.SideBuy, 1)
	for name, s := range map[string]executionapp.OpenSale{
		"by its intent":    {OpenOrder: executionapp.OpenOrder{Intent: "buy-1"}, Fief: "fief-1"},
		"by its reference": {OpenOrder: executionapp.OpenOrder{Account: gatewayAccount}, Ref: ref("fief-1", "buy-1")},
		"by nothing":       {},
	} {
		if err := f.gateway.CancelSale(t.Context(), &s, ownerSessionID); !errors.Is(err, executionapp.ErrNotOwnersSale) {
			t.Errorf("cancelling it %s: %v, want ErrNotOwnersSale", name, err)
		}
	}
	if err := f.gateway.CancelSale(t.Context(), &executionapp.OpenSale{OpenOrder: executionapp.OpenOrder{Intent: "none"}, Fief: "fief-1"}, ownerSessionID); !errors.Is(err, executionapp.ErrUnknownIntent) {
		t.Errorf("cancelling a sale nobody knows: %v, want ErrUnknownIntent", err)
	}
	f.run(t)
	f.wantBroker(t, 1, 1)
}

// TestARevocationLeavesTheOwnersSaleOpen revokes a fief whose sale by the owner is open at the broker:
// the gateway cancels nothing of it, the fief's page still lists it, and the owner cancels it then.
func TestARevocationLeavesTheOwnersSaleOpen(t *testing.T) {
	t.Parallel()
	f, ctx := newGatewayFixture(t), t.Context()
	f.halted(t)
	f.saleOpen(t)
	sale, pages := f.saleID(t), f.pages()
	page, err := pages.Fief(ctx, "fief-1")
	noErr(t, "reading the page", err)
	if r := page.Reservations; len(r) != 1 || r[0].ID != string(sale) || !r[0].Owners {
		t.Errorf("before the revocation the page has the reservations %+v, want the owner's sale alone", r)
	}
	wantOpenOrders(t, &page, 0)
	_, err = f.gateway.Revoke(ctx, revoking("fief-1"))
	noErr(t, "revoking", err)
	for range 2 {
		f.clock.pass(past)
		f.run(t)
	}
	f.wantFief(t, "fief-1", fiefs.StateRevoked, "")
	if f.openSale() == "" {
		t.Error("the revocation cancelled the owner's sale")
	}
	if page, err = pages.Fief(ctx, "fief-1"); err != nil || !page.Connected {
		t.Errorf("the revoked fief's page says connected %t (%v), want its account's connection", page.Connected, err)
	}
	waiting, err := pages.Waiting(ctx, "fief-1")
	noErr(t, "reading what waits", err)
	if len(waiting.OwnSales) != 1 || waiting.OwnSales[0].ID != string(sale) {
		t.Errorf("the revoked fief's page lists the sales %+v, want %s", waiting.OwnSales, sale)
	}
	noErr(t, "cancelling the sale", f.gateway.CancelSale(ctx, &executionapp.OpenSale{Fief: "fief-1", OpenOrder: executionapp.OpenOrder{Intent: sale}}, ownerSessionID))
	f.run(t)
	f.wantSaleEnded(t, sale, 0, "released cancelled 0")
}
