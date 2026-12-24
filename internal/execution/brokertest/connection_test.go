package brokertest_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	"github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/execution/brokertest"
	"github.com/arkadiuss/openfief/internal/ledger"
)

const paper ledger.AccountID = "paper-1"

// connected returns a connection to newBroker's, and a buy of 10 units at 50 PLN.
func connected(t *testing.T) (*brokertest.Connection, *app.PlaceOrder) {
	t.Helper()
	b, ins := newBroker(t)
	return brokertest.Connect(b), &app.PlaceOrder{
		Ref: "ref-1", Account: paper, Instrument: ins[1], Side: execution.SideBuy, Quantity: units(10), Limit: pln(t, "50"),
	}
}

// events returns the events after the cursor.
func events(t *testing.T, c *brokertest.Connection, after string) []app.BrokerEvent {
	t.Helper()
	out, _, err := c.Events(t.Context(), paper, after)
	noErr(t, err)
	return out
}

// noErr fails the test on err.
func noErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// mustPlace places o.
func mustPlace(t *testing.T, c *brokertest.Connection, o *app.PlaceOrder) execution.BrokerOrderID {
	t.Helper()
	id, err := c.Place(t.Context(), o)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestConnectionReportsAnOrdersLife(t *testing.T) {
	t.Parallel()
	c, o := connected(t)
	id := mustPlace(t, c, o)
	_, err := c.Fill(id, units(4))
	noErr(t, err)
	noErr(t, c.Cancel(t.Context(), paper, o.Ref))
	got := events(t, c, "")
	if len(got) != 3 {
		t.Fatalf("%d events, want 3", len(got))
	}
	want := app.BrokerEvent{
		Kind: app.EventCancelled, Ref: o.Ref, BrokerID: id, Quantity: o.Quantity, Limit: o.Limit, Filled: units(4), Reference: "sim-cancel-1",
		Instrument: o.Instrument, Side: o.Side,
	}
	if diff := cmp.Diff(want, got[2]); diff != "" {
		t.Errorf("the confirmation (-want +got):\n%s", diff)
	}
	if rest := events(t, c, "3"); len(rest) != 0 {
		t.Errorf("after the cursor: %v, want nothing", rest)
	}
	orders, err := c.Orders(t.Context(), paper, []execution.ClientRef{o.Ref, "other"})
	if err != nil || len(orders) != 1 || orders[0].State != execution.ReportedCancelled || !orders[0].Filled.Equal(units(4)) {
		t.Errorf("the order is %+v, %v", orders, err)
	}
}

// TestConnectionTakesAReferenceTwice checks that the simulated broker is no help
// against placing an order twice.
func TestConnectionTakesAReferenceTwice(t *testing.T) {
	t.Parallel()
	c, o := connected(t)
	mustPlace(t, c, o)
	mustPlace(t, c, o)
	if open, err := c.OpenOrders(t.Context(), paper); err != nil || len(open) != 2 || open[1].Ref != o.Ref {
		t.Errorf("open orders are %+v, %v, want two", open, err)
	}
}

func TestConnectionFaultsOfPlacing(t *testing.T) {
	t.Parallel()
	for fault, want := range map[brokertest.Fault][2]int{ // Orders at the broker at once, and after Land.
		brokertest.LoseReply: {1, 1}, brokertest.LoseRequest: {0, 0}, brokertest.DelayRequest: {0, 1},
	} {
		c, o := connected(t)
		c.FaultNext(fault)
		if _, err := c.Place(t.Context(), o); !errors.Is(err, brokertest.ErrLost) || errors.Is(err, app.ErrBrokerRejected) {
			t.Errorf("%s: %v, want ErrLost", fault, err)
		}
		before := len(c.IDs(o.Ref))
		c.Land()
		if got := [2]int{before, len(c.IDs(o.Ref))}; got != want {
			t.Errorf("%s: the broker has %v orders, want %v", fault, got, want)
		}
	}
}

// TestConnectionRejectsLate checks that the rejection is told later, and nothing at
// once.
func TestConnectionRejectsLate(t *testing.T) {
	t.Parallel()
	c, o := connected(t)
	c.FaultNext(brokertest.RejectLate)
	if _, err := c.Place(t.Context(), o); !errors.Is(err, brokertest.ErrLost) {
		t.Errorf("placing: %v, want ErrLost", err)
	}
	if got := events(t, c, ""); len(got) != 0 || len(c.IDs(o.Ref)) != 0 {
		t.Errorf("%d events and %d orders, want none", len(got), len(c.IDs(o.Ref)))
	}
	c.Release()
	if got := events(t, c, ""); len(got) != 1 || got[0].Kind != app.EventRejected {
		t.Errorf("the events are %+v, want the rejection", got)
	}
}

// TestConnectionForgetsAndLags has the broker's list lag behind, and then forget
// the order once it is done.
func TestConnectionForgetsAndLags(t *testing.T) {
	t.Parallel()
	c, o := connected(t)
	c.Lose(app.EventCancelled)
	mustPlace(t, c, o)
	shown := func() string {
		t.Helper()
		orders, err := c.Orders(t.Context(), paper, []execution.ClientRef{o.Ref})
		noErr(t, err)
		open, err := c.OpenOrders(t.Context(), paper)
		noErr(t, err)
		if len(orders) == 0 {
			return "none"
		}
		return fmt.Sprintf("%s, %d open", orders[0].State, len(open))
	}
	if got := events(t, c, ""); len(got) != 1 || got[0].Kind != app.EventAccepted {
		t.Errorf("the events are %+v, want the acceptance", got)
	}
	c.Cut(time.Unix(100, 0))
	c.FreezeOrders()
	noErr(t, c.Cancel(t.Context(), paper, o.Ref))
	if got := shown(); got != "open, 1 open" {
		t.Errorf("while the list lags it shows %s", got)
	}
	c.ThawOrders()
	if got := shown(); got != "cancelled, 0 open" {
		t.Errorf("the list shows %s", got)
	}
	if got := events(t, c, ""); len(got) != 0 {
		t.Errorf("the events are %+v, want no lost cancel", got)
	}
	c.Cut(time.Unix(200, 0))
	if got := shown(); got != "none" {
		t.Errorf("once forgotten the list shows %s", got)
	}
	if got := events(t, c, ""); len(got) != 0 {
		t.Errorf("the events are %+v, want none from before it forgot", got)
	}
}

// TestConnectionSaysWhatItRemembers checks that a broker that forgot remembers what
// was open since then, and nothing from before, as long as it can be asked.
func TestConnectionSaysWhatItRemembers(t *testing.T) {
	t.Parallel()
	c, _ := connected(t)
	both := brokertest.Connections{paper: c}
	if knows, err := both.Remembers(t.Context(), paper, time.Time{}); err != nil || !knows {
		t.Errorf("one that never forgot remembers: %t, %v", knows, err)
	}
	c.Cut(time.Unix(200, 0))
	for at, want := range map[int64]bool{199: false, 200: true, 201: true} {
		if knows, err := both.Remembers(t.Context(), paper, time.Unix(at, 0)); err != nil || knows != want {
			t.Errorf("it remembers since %d: %t, %v, want %t", at, knows, err, want)
		}
	}
	c.Disconnect()
	if _, err := both.Remembers(t.Context(), paper, time.Unix(201, 0)); !errors.Is(err, brokertest.ErrDisconnected) {
		t.Errorf("disconnected: %v, want ErrDisconnected", err)
	}
	if _, err := both.Remembers(t.Context(), "account-9", time.Unix(201, 0)); err == nil {
		t.Error("an account nobody has remembers")
	}
}

// TestConnectionsFailApart checks that events fail alone, and one account's calls
// hang alone, until they are resumed.
func TestConnectionsFailApart(t *testing.T) {
	t.Parallel()
	c, o := connected(t)
	both := brokertest.Connections{paper: c}
	c.Deafen(true)
	if _, _, err := both.Events(t.Context(), paper, ""); !errors.Is(err, brokertest.ErrDisconnected) {
		t.Errorf("the events: %v, want ErrDisconnected", err)
	}
	_, err := both.Place(t.Context(), o)
	noErr(t, err)
	if _, err := both.Holdings(t.Context(), "another"); !errors.Is(err, brokertest.ErrOtherAccount) {
		t.Errorf("another account: %v, want ErrOtherAccount", err)
	}
	c.Hang()
	done := make(chan error)
	go func() { done <- both.Cancel(t.Context(), paper, o.Ref) }()
	select {
	case err := <-done:
		t.Fatalf("the cancel doesn't hang: %v", err)
	default:
	}
	c.Resume()
	noErr(t, <-done)
	c.Hang()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := c.Cancel(ctx, paper, o.Ref); !errors.Is(err, brokertest.ErrLost) {
		t.Errorf("a call that hung until its context ended: %v, want ErrLost", err)
	}
}

func TestConnectionHoldsRepeatsAndReverses(t *testing.T) {
	t.Parallel()
	c, o := connected(t)
	id := mustPlace(t, c, o)
	_, err := c.FillLate(id, units(1))
	noErr(t, err)
	c.OverReportNext(units(2))
	noErr(t, c.Cancel(t.Context(), paper, o.Ref))
	c.Release()
	c.Repeat()
	after := events(t, c, "1")
	got := make([]app.BrokerEventKind, 0, len(after))
	for i := range after {
		got = append(got, after[i].Kind)
	}
	want := []app.BrokerEventKind{app.EventCancelled, app.EventFill, app.EventAccepted, app.EventCancelled, app.EventFill}
	if !slices.Equal(got, want) {
		t.Errorf("events are %v, want %v", got, want)
	}
	if !after[0].Filled.Equal(units(3)) {
		t.Errorf("the cancel confirms %s filled, want 1 and 2 more", after[0].Filled)
	}
}

// TestConnectionFailsWithoutDoingAnything checks calls while it is disconnected,
// after their time and about another account.
func TestConnectionFailsWithoutDoingAnything(t *testing.T) {
	t.Parallel()
	over, cancel := context.WithCancel(t.Context())
	cancel()
	for want, call := range map[error]struct {
		ctx     context.Context //nolint:containedctx // a case of the table
		account ledger.AccountID
		down    bool
	}{
		brokertest.ErrDisconnected: {t.Context(), paper, true},
		brokertest.ErrLost:         {over, paper, false},
		brokertest.ErrOtherAccount: {t.Context(), "paper-2", false},
	} {
		c, o := connected(t)
		if call.down {
			c.Disconnect()
		}
		o.Account = call.account
		_, placed := c.Place(call.ctx, o)
		_, orders := c.Orders(call.ctx, call.account, nil)
		_, open := c.OpenOrders(call.ctx, call.account)
		_, held := c.Holdings(call.ctx, call.account)
		_, cash := c.Cash(call.ctx, call.account)
		_, _, events := c.Events(call.ctx, call.account, "")
		for _, err := range []error{placed, orders, open, held, cash, events, c.Cancel(call.ctx, call.account, o.Ref)} {
			if !errors.Is(err, want) {
				t.Errorf("%v, want %v", err, want)
			}
		}
		if n := c.Placed(); n != 0 {
			t.Errorf("%v: the broker has %d orders, want none", want, n)
		}
	}
}

func TestConnectionFreezesItsFigures(t *testing.T) {
	t.Parallel()
	c, o := connected(t)
	id := mustPlace(t, c, o)
	c.Freeze()
	if _, err := c.Fill(id, units(10)); err != nil {
		t.Fatal(err)
	}
	if held, err := c.Holdings(t.Context(), paper); err != nil || !held[o.Instrument].Equal(units(20)) {
		t.Errorf("frozen, it holds %s, %v, want 20", held[o.Instrument], err)
	}
	c.Thaw()
	if held, err := c.Holdings(t.Context(), paper); err != nil || !held[o.Instrument].Equal(units(30)) {
		t.Errorf("it holds %s, %v, want 30", held[o.Instrument], err)
	}
}
