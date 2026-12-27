package main

import (
	"errors"
	"testing"
	"time"

	attentiondomain "github.com/arkadiuss/openfief/internal/attention"
	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// How an intent ends when its time is over (D-306): one that the owner places by hand as the
// next session opens, and one at the broker by the cancel of its order.

// expires says that the intent buy-1 can't be ended now, or can.
func (f *handFixture) expires(t *testing.T, fails error, want string) {
	t.Helper()
	if _, err := f.ledger.Expire(t.Context(), "buy-1"); !errors.Is(err, fails) {
		t.Errorf("at %s ending it: %v, want %v", f.at, err, fails)
	}
	f.want(t, "buy-1", want)
}

// TestAManualIntentEndsAsTheNextSessionOpens has the session of an intent close that the owner
// hasn't marked: it waits, with what it reserved, until the next session opens by the calendar
// as it is then, and while the calendar can't be read.
func TestAManualIntentEndsAsTheNextSessionOpens(t *testing.T) {
	t.Parallel()
	const waits = "awaiting_approval"
	f := newHandFixture(t)
	closes := f.at.Add(6 * time.Hour)
	f.sources.market.Closes, f.sources.opens = closes, closes.Add(16*time.Hour)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.expires(t, nil, waits)
	f.at = closes
	f.expires(t, nil, waits)
	f.at = f.sources.opens.Add(-time.Second)
	f.expires(t, nil, waits)
	f.at = f.sources.opens
	f.sources.down = "calendar"
	f.expires(t, executionapp.ErrUnavailable, waits)
	// The session that was to open now is moved by a day.
	f.sources.down, f.sources.opens = "", f.sources.opens.Add(24*time.Hour)
	f.expires(t, nil, waits)
	if n := f.reservations(t); n != 1 {
		t.Errorf("%d reservations are open while it waits, want one", n)
	}
	f.at = f.sources.opens
	f.expires(t, nil, "released")
	if n := f.reservations(t); n != 0 {
		t.Errorf("%d reservations are open once it ended, want none", n)
	}
}

// TestAMarkedIntentDoesNotEnd has the owner mark an intent after its session closed, and the
// calendar move the next opening back and forth: it waits for its import however late it is.
func TestAMarkedIntentDoesNotEnd(t *testing.T) {
	t.Parallel()
	f := newHandFixture(t)
	closes := f.at.Add(6 * time.Hour)
	f.sources.market.Closes, f.sources.opens = closes, closes.Add(16*time.Hour)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 10)
	f.at = closes.Add(time.Hour)
	f.expires(t, nil, "awaiting_approval")
	f.mark(t, "buy-1")
	marked := f.where(t, "buy-1")
	for _, opens := range []time.Time{closes, closes.Add(40 * time.Hour)} {
		f.sources.opens = opens
		f.at = closes.Add(30 * 24 * time.Hour)
		f.expires(t, execution.ErrTransition, marked)
	}
}

// TestOnlyManualIntentsWaitForTheNextSession has an intent expire that the owner is asked to
// approve: it ends at once, also when the calendar can't be read.
func TestOnlyManualIntentsWaitForTheNextSession(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	f.sources.market.Closes = f.at.Add(time.Hour)
	f.sources.opens = f.at.Add(20 * time.Hour)
	f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
	f.at, f.sources.down = f.at.Add(time.Hour), "calendar"
	_, err := f.ledger.Expire(t.Context(), "buy-1")
	noErr(t, "ending it", err)
	if got := f.state(t, "buy-1"); got != "released" {
		t.Errorf("the intent is %s, want it released", got)
	}
}

// TestExpiryCancelsAnOrderAtTheBroker has an intent expire whose order is open at the broker,
// filled in part, or sent without an answer: the order is cancelled, what it filled stays, and
// the rest is released. Before that the order is left alone.
func TestExpiryCancelsAnOrderAtTheBroker(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		filled int64
		lost   bool
		ends   string
	}{
		"open":           {ends: "released cancelled 0"},
		"filled in part": {filled: 4, ends: "routed committed 4"},
		"unanswered":     {lost: true, ends: "released cancelled 0"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.trading(t, "fief-1")
			f.sources.market.Closes = f.clock.now().Add(5 * time.Minute)
			f.routed(t, "fief-1", "buy-1", execution.SideBuy, 10)
			if tt.lost {
				f.placingFails(t, "buy-1", brokertest.LoseReply)
			} else {
				noErr(t, "placing", f.gateway.Place(t.Context(), "buy-1"))
			}
			if tt.filled > 0 {
				f.brokerFills(t, f.onlyOrder(t, ref("fief-1", "buy-1")), tt.filled)
			}
			f.clock.pass(4 * time.Minute)
			f.run(t)
			f.wantBroker(t, 1, 1)
			f.clock.pass(time.Minute)
			f.run(t)
			f.run(t)
			f.want(t, "buy-1", tt.ends)
			f.wantBroker(t, 1, 0)
			f.wantFief(t, "fief-1", fiefs.StateActive, "")
			if n := one[int](t, f.ledgerFixture, "SELECT count(*) FROM fiefs.reservation WHERE released_at IS NULL"); n != 0 {
				t.Errorf("%d reservations are open, want none", n)
			}
		})
	}
}

// saleOpenAtTheClose has a sale of fief-1's 10 units open, of which sold are sold, four minutes
// into a session that has five left. It returns the name of the item that would tell of it.
func (f *told) saleOpenAtTheClose(t *testing.T, sold int64) string {
	t.Helper()
	f.halted(t)
	f.sources.market.Closes = f.clock.now().Add(5 * time.Minute)
	f.saleOpen(t)
	if sold > 0 {
		f.brokerFills(t, f.openSale(), sold)
	}
	f.clock.pass(4 * time.Minute)
	f.run(t)
	if open := f.openSale() != ""; open != (sold < 10) {
		t.Errorf("before its session closes the sale is open: %t", open)
	}
	return "sale-unsold account-1/" + string(f.saleID(t))
}

// closed has the session close and checks how the sale ended.
func (f *told) closed(t *testing.T, sold int64, ends string) {
	t.Helper()
	f.clock.pass(time.Minute)
	f.run(t)
	f.run(t)
	f.wantSaleEnded(t, f.saleID(t), sold, ends)
}

// TestTheOwnersSaleEndsWithItsSession has the session of the owner's own sale close: its order
// is cancelled, and the owner is told, once, where units are left unsold.
func TestTheOwnersSaleEndsWithItsSession(t *testing.T) {
	t.Parallel()
	for sold, ends := range map[int64]string{0: "released cancelled 0", 4: "routed committed 4", 10: "routed reconciled 10"} {
		t.Run(ends, func(t *testing.T) {
			t.Parallel()
			f := newTold(t)
			item := f.saleOpenAtTheClose(t, sold)
			if _, early := f.sweep(t)[item]; early {
				t.Error("told of the sale before its session closed")
			}
			f.closed(t, sold, ends)
			f.sweep(t)
			it, there := f.sweep(t)[item]
			if there != (sold < 10) {
				t.Fatalf("with %d of 10 sold, told of units unsold: %t", sold, there)
			}
			if there && (it.State() != attentiondomain.StateOpen || len(it.Changes) != 1) {
				t.Errorf("the item is %s after %d changes, want it open and told once", it.State(), len(it.Changes))
			}
		})
	}
}

// TestNobodyIsToldOfASaleTheyCancelled has the owner cancel their sale before its session closes.
func TestNobodyIsToldOfASaleTheyCancelled(t *testing.T) {
	t.Parallel()
	f := newTold(t)
	item := f.saleOpenAtTheClose(t, 0)
	s := &executionapp.OpenSale{OpenOrder: executionapp.OpenOrder{Account: gatewayAccount, Intent: f.saleID(t)}, Fief: "fief-1"}
	noErr(t, "cancelling", f.gateway.CancelSale(t.Context(), s, ownerSessionID))
	f.closed(t, 0, "released cancelled 0")
	if _, there := f.sweep(t)[item]; there {
		t.Error("the owner is told of a sale they cancelled")
	}
}

// TestASaleTheBrokerNeverGotIsToldOfToo has the owner's sale end while the broker is away.
func TestASaleTheBrokerNeverGotIsToldOfToo(t *testing.T) {
	t.Parallel()
	f := newTold(t)
	f.halted(t)
	f.sources.market.Closes = f.clock.now().Add(time.Minute)
	noErr(t, "selling", f.sellAll(t))
	f.clock.pass(time.Minute)
	f.run(t)
	f.wantSaleEnded(t, f.saleID(t), 0, "released cancelled 0")
	item := "sale-unsold account-1/" + string(f.saleID(t))
	says(t, f.sweep(t), item, "ended with its trading session")
}

// TestWhenTheOwnersSaleEnds checks what a sale is stored with: the close of its session, or no
// end while that isn't known; and that none is made once the session has closed meanwhile.
func TestWhenTheOwnersSaleEnds(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		in    time.Duration
		down  string
		fails error
		want  string
	}{
		"in its session":        {in: time.Hour, want: "the close"},
		"the close isn't known": {in: time.Hour, down: "calendar", want: "none"},
		"closed meanwhile":      {fails: executionapp.ErrUnavailable, want: "no sale"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGatewayFixture(t)
			f.halted(t)
			f.sources.market.Closes, f.sources.down = f.clock.now().Add(tt.in), tt.down
			if err := f.sellAll(t); !errors.Is(err, tt.fails) {
				t.Errorf("selling: %v, want %v", err, tt.fails)
			}
			got := one[string](t, f.ledgerFixture, `SELECT COALESCE((SELECT CASE WHEN expires_at IS NULL THEN 'none' WHEN expires_at = $1 THEN 'the close' ELSE 'another time' END
				FROM execution.intent WHERE origin = 'sell_all'), 'no sale')`, f.sources.market.Closes)
			if got != tt.want {
				t.Errorf("the sale ends at %s, want %s", got, tt.want)
			}
		})
	}
}

// TestALostSaleThatLandsAfterItsSessionIsCancelled has the broker's answer to the owner's sale
// never come, so nobody can say whether it is there. Its fief was halted before, and a halt leaves
// the owner's sale alone, so only the end of its session has it cancelled: also when it reaches
// the broker after that.
func TestALostSaleThatLandsAfterItsSessionIsCancelled(t *testing.T) {
	t.Parallel()
	f := newGatewayFixture(t)
	f.halted(t)
	f.sources.market.Closes = f.clock.now().Add(20 * time.Minute)
	noErr(t, "selling", f.sellAll(t))
	f.conn.FaultNext(brokertest.DelayRequest)
	f.conn.Silence(true)
	if err := f.gateway.PlaceOrders(t.Context()); !errors.Is(err, brokertest.ErrLost) {
		t.Fatalf("placing: %v, want the lost answer", err)
	}
	f.tryFor(t, 10*time.Minute)
	pl, err := f.gatewayStore.Placement(t.Context(), f.saleID(t))
	noErr(t, "the placement", err)
	if pl.State != executionapp.PlacementUnknown {
		t.Fatalf("the placement is %s, want unknown", pl.State)
	}
	asked := func() int { return one[int](t, f.ledgerFixture, "SELECT count(*) FROM execution.cancel_request") }
	if n := asked(); n != 0 {
		t.Errorf("%d cancels were asked for before the session closed", n)
	}
	f.clock.pass(10 * time.Minute)
	f.tryOnce(t, 0)
	if n := asked(); n != 1 {
		t.Errorf("%d cancels were asked for once it closed, want the sale's", n)
	}
	f.conn.Silence(false)
	f.conn.Land()
	f.tryFor(t, time.Minute)
	f.wantBroker(t, 3, 1) // What was bought before, another fief's open order and the sale.
	f.want(t, string(f.saleID(t)), "released cancelled 0")
}
