package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
)

// Making a suspended fief active again, asked for and approved (D-270, D-292).

// askAgain asks for the approval that makes fief-1 active again on the terms.
func askAgain(terms *fiefsapp.ReapprovalTerms) func(*testing.T, *fiefApprovalWorld) (fiefsapp.RequestID, error) {
	return func(t *testing.T, w *fiefApprovalWorld) (fiefsapp.RequestID, error) {
		t.Helper()
		return w.served.asking.AskReapproval(t.Context(), ownerSessionID, "fief-1", terms)
	}
}

// suspends has fief-1 be suspended.
func suspends(why fiefs.Suspension) func(*testing.T, *fiefApprovalWorld) {
	return func(t *testing.T, w *fiefApprovalWorld) {
		t.Helper()
		out, err := w.ledger.Suspend(t.Context(), "fief-1", why)
		noErr(t, "suspending", err)
		if out.Fief != fiefs.StateSuspended {
			t.Fatalf("the fief is %s, want it suspended", out.Fief)
		}
	}
}

// suspended opens fief-1 in autotrade and suspends it.
func suspended(t *testing.T, w *fiefApprovalWorld) {
	t.Helper()
	w.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	suspends(fiefs.SuspensionReconciliation)(t, w)
}

// again makes fief-1 active on another approval than the one under test.
func (w *fiefApprovalWorld) again(t *testing.T) {
	t.Helper()
	by, err := w.ledger.ByHand(t.Context(), "fief-1")
	noErr(t, "what was settled by hand", err)
	r := &fiefs.Reactivation{Approval: newApproval(), AnsweredFills: by.Fills}
	for _, id := range by.Orders {
		r.SettledOrders = append(r.SettledOrders, string(id))
	}
	_, err = w.ledger.Reapprove(t.Context(), "fief-1", r)
	noErr(t, "approving on another approval", err)
}

// found stores a comparison of account-1 that found a difference of fief-1's units, there
// since since.
func (w *fiefApprovalWorld) found(t *testing.T, since time.Time, confirmed bool) {
	t.Helper()
	w.compared(t, since, "", []execution.Finding{w.short(since, 1, confirmed)})
}

// short is a difference of units of fief-1's, of which the broker lacks some.
func (w *fiefApprovalWorld) short(since time.Time, units int64, confirmed bool) execution.Finding {
	return execution.Finding{
		Difference: execution.Difference{Kind: execution.DiffMissingUnits, Fief: "fief-1", Instrument: w.in, Ledger: kernel.NewDecimal(5, 0), Broker: kernel.NewDecimal(5-units, 0)},
		Since:      since, Confirmed: confirmed,
	}
}

// compared stores a comparison of account-1 with the findings, or one that failed.
func (w *fiefApprovalWorld) compared(t *testing.T, since time.Time, failed executionapp.FailedSide, findings []execution.Finding) {
	t.Helper()
	store := executionpg.New(joined(w.pool))
	latest, err := store.Latest(t.Context(), "account-1")
	noErr(t, "the latest comparison", err)
	c := &executionapp.Comparison{Account: "account-1", Started: since, Failed: failed, Findings: findings}
	id, err := store.Compared(t.Context(), c, latest.Last.ID, since)
	noErr(t, "storing the comparison", err)
	if id == 0 {
		t.Fatal("the comparison isn't stored")
	}
}

// strays reports for buy-2, whose order is done, a fill of an order that isn't the fief's,
// and has the owner say so.
func (w *fiefApprovalWorld) strays(t *testing.T, id fiefs.FillID, answered bool) {
	t.Helper()
	order := &execution.Order{BrokerID: "order-other", Account: "account-1", Quantity: quantity(1), Limit: zloty(t, "100"), Side: execution.SideSell, Instrument: w.in}
	fill := w.fillOf(t, string(id), 1)
	fill.ID = id
	got, err := w.ledger.Fill(t.Context(), "buy-2", order, fill)
	noErr(t, "filling", err)
	if got.Unbooked == "" {
		t.Fatal("the fill was booked")
	}
	if answered {
		w.answers(t, "fief-1", w.keptFor(t, "fief-1"))
	}
}

// settles has the broker say that a done order of the fief filled by one unit more, whose
// fill never comes, and the owner settle the order at what is booked.
func (w *fiefApprovalWorld) settles(t *testing.T, id execution.IntentID, received uint64) {
	t.Helper()
	_, err := w.ledger.ConfirmCancel(t.Context(), id, w.confirms(int64(received), 1)) //nolint:gosec // a small number of the test's
	noErr(t, "correcting", err)
	_, err = w.ledger.SettleAtBooked(t.Context(), id, ownerSessionID)
	noErr(t, "settling at what is booked", err)
}

// byHand opens fief-1 with a buy of buy-1 filled and one of buy-2 cancelled with nothing
// filled, and suspends it.
func byHand(t *testing.T, w *fiefApprovalWorld) {
	t.Helper()
	w.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
	w.buy(t, "fief-1", "buy-1", 1)
	id := w.place(t, "fief-1", "buy-2", execution.SideBuy, 3)
	w.confirm(t, id, 0)
	_, err := w.ledger.Settle(t.Context(), id)
	noErr(t, "settling", err)
	suspends(fiefs.SuspensionReconciliation)(t, w)
}

// signedAgain returns what the request has the owner sign.
func (w *fiefApprovalWorld) signedAgain(t *testing.T, id fiefsapp.RequestID) approvals.Reapproval {
	t.Helper()
	c, err := approvals.Decode[approvals.Reapproval](w.request(t, id).Request.Item.Content.Bytes)
	noErr(t, "reading the content", err)
	return c
}

// TestReapprovalCarriesModeAndSettings checks that one approval makes the fief active again
// with the mode, all three settings, the top-up and the restoring that it names, and that
// what isn't named stays (D-270).
func TestReapprovalCarriesModeAndSettings(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	suspended(t, w)
	var err error
	w.sources.oldest, err = kernel.ParseDate("2026-10-30")
	noErr(t, "the day of the price", err)
	id, err := askAgain(&fiefsapp.ReapprovalTerms{Gains: fiefs.GainsCompound, Ceiling: zloty(t, "9000"), TopUp: zloty(t, "250"), Restore: true})(t, w)
	noErr(t, "asking", err)
	pln := func(n string) approvals.Amount { return approvals.Amount{Amount: n, Currency: "PLN"} }
	ceiling, topUp := pln("9000"), pln("250")
	got := w.signedAgain(t, id)
	want := got
	want.Was = approvals.Autonomy{Mode: "autotrade", Gains: "sweep", DrawdownLimit: "20"}
	want.To = approvals.Autonomy{Mode: "autotrade", Gains: "compound", Ceiling: &ceiling, DrawdownLimit: "20"}
	want.Suspension.Cause, want.TopUp, want.RestoreExitReserve = "reconciliation_mismatch", &topUp, true
	want.Worth = approvals.Worth{Oldest: "2026-10-30", Peak: pln("5625"), Value: pln("5000"), Fall: "11.11111112"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("the owner signs something else (-want +got):\n%s", diff)
	}
	w.wantTaken(t, id)
	r := w.get(t, "fief-1")
	now := fmt.Sprintf("%s %s %s %s %s", r.Fief.State, r.Fief.Mode, r.Fief.Budget.Gains(), r.Fief.Budget.Record().Ceiling.Amount(), r.Fief.DrawdownLimit)
	if now != "active autotrade compound 9000 20" {
		t.Errorf("the fief is %s", now)
	}
	const asked = "SELECT asked FROM fiefs.decision WHERE approval_ref = $1"
	if got := one[string](t, w.ledgerFixture, asked, string(id)); got != "autotrade compound 9000PLN 20 250PLN true agent:uid-of-agent-1" {
		t.Errorf("the decision is stored as %q", got)
	}
}

// TestReapprovalNamesWhatWasSettledByHand checks that the owner signs each order they
// settled and each fill they answered for, with what it traded, and that the approval names
// them (D-292, D-294).
func TestReapprovalNamesWhatWasSettledByHand(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	byHand(t, w)
	const strange = "exec \"x\"\nMode: \u202ekill"
	w.strays(t, strange, true)
	w.settles(t, "buy-2", 2)
	id, err := askAgain(&fiefsapp.ReapprovalTerms{})(t, w)
	noErr(t, "asking", err)
	c := w.signedAgain(t, id)
	price, symbol := approvals.Amount{Amount: "100", Currency: "PLN"}, approvals.Quote(w.in.Symbol)
	order := approvals.SettledOrder{Intent: `"buy-2"`, Side: "buy", ISIN: w.in.ISIN.String(), Symbol: symbol, Units: "3", Filled: "0", Limit: price}
	fill := approvals.AnsweredFill{
		Fill: `"exec \"x\"\nMode: \u202ekill"`, Order: `"order-other"`, Account: `"account-1"`, Side: "sell", ISIN: w.in.ISIN.String(), Symbol: symbol, Units: "1", Price: price,
	}
	if !slices.Equal(c.SettledOrders, []approvals.SettledOrder{order}) || !slices.Equal(c.AnsweredFills, []approvals.AnsweredFill{fill}) {
		t.Errorf("the owner signs %+v and %+v", c.SettledOrders, c.AnsweredFills)
	}
	w.wantTaken(t, id)
	const named = `SELECT (SELECT count(*) FROM execution.settled_by_owner WHERE approval_id = $1) + (SELECT count(*) FROM execution.kept_fill_answer WHERE approval_id = $1)`
	if n := one[int](t, w.ledgerFixture, named, string(id)); n != 2 {
		t.Errorf("%d words of the owner's are named by the approval, want 2", n)
	}
	// What an approval named is named by no other.
	suspends(fiefs.SuspensionLeaseBreach)(t, w)
	id, err = askAgain(&fiefsapp.ReapprovalTerms{})(t, w)
	noErr(t, "asking after the next suspension", err)
	if c := w.signedAgain(t, id); len(c.SettledOrders)+len(c.AnsweredFills) != 0 {
		t.Errorf("the next approval names %+v and %+v again", c.SettledOrders, c.AnsweredFills)
	}
}

// changedSince is something that happens between the request and its use, after which the
// owner would sign for a fief they didn't see.
type changedSince struct {
	before, then func(t *testing.T, w *fiefApprovalWorld)
	// rule is the one the request ends by, empty when the approval is taken.
	rule string
	// stuck says that the owner can't ask again at once.
	stuck bool
}

func changesSince() map[string]changedSince {
	twice := func(why fiefs.Suspension) func(*testing.T, *fiefApprovalWorld) {
		return func(t *testing.T, w *fiefApprovalWorld) { t.Helper(); w.again(t); suspends(why)(t, w) }
	}
	finds := func(after time.Duration, confirmed bool) func(*testing.T, *fiefApprovalWorld) {
		return func(t *testing.T, w *fiefApprovalWorld) { t.Helper(); w.found(t, w.at.Add(after), confirmed) }
	}
	differs := func(t *testing.T, w *fiefApprovalWorld) { t.Helper(); suspended(t, w); w.found(t, w.at, true) }
	const changed = "changed_since"
	latest := func(failed executionapp.FailedSide, units ...int64) func(*testing.T, *fiefApprovalWorld) {
		return func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			findings := make([]execution.Finding, 0, len(units))
			for _, n := range units {
				findings = append(findings, w.short(w.at, n, true))
			}
			w.compared(t, w.at, failed, findings)
		}
	}
	// As if the kill had missed the request, which it ends.
	killed := func(scope fiefsapp.Scope) func(*testing.T, *fiefApprovalWorld) {
		return func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			id := w.records(t, scope)
			noErr(t, "finishing the kill", w.store.InTx(t.Context(), func(ctx context.Context) error {
				return w.store.FinishKills(ctx, scope, []fiefsapp.KillID{id})
			}))
			noErr(t, "clearing", w.clear(t, scope, newApproval()))
		}
	}
	return map[string]changedSince{
		"suspended again for another cause":   {suspended, twice(fiefs.SuspensionLeaseBreach), changed, false},
		"suspended again for the same":        {suspended, twice(fiefs.SuspensionReconciliation), changed, false},
		"active by now":                       {suspended, func(t *testing.T, w *fiefApprovalWorld) { t.Helper(); w.again(t) }, changed, true},
		"a first difference":                  {suspended, finds(0, true), changed, false},
		"another difference":                  {differs, finds(time.Hour, true), changed, false},
		"the same difference, found again":    {differs, finds(0, true), "", false},
		"the same difference, grown":          {differs, latest("", 5), changed, false},
		"a difference that is gone":           {differs, latest(""), changed, false},
		"a comparison that failed":            {differs, latest(executionapp.FailedBroker), "", false},
		"a kill of everything, cleared":       {suspended, killed(fiefsapp.Scope{}), changed, false},
		"a kill of its sleeve, cleared":       {suspended, killed(fiefsapp.Scope{Sleeve: "sleeve-1"}), changed, false},
		"a kill of its agent, cleared":        {suspended, killed(fiefsapp.Scope{Agent: "agent-1"}), changed, false},
		"a kill of another agent, cleared":    {suspended, killed(fiefsapp.Scope{Agent: "agent-2"}), "", false},
		"a difference that isn't confirmed":   {suspended, finds(0, false), "", false},
		"a fill answered for":                 {byHand, func(t *testing.T, w *fiefApprovalWorld) { t.Helper(); w.strays(t, "exec-late", true) }, changed, false},
		"a fill kept":                         {byHand, func(t *testing.T, w *fiefApprovalWorld) { t.Helper(); w.strays(t, "exec-late", false) }, "kept_fill", true},
		"an order settled":                    {byHand, func(t *testing.T, w *fiefApprovalWorld) { t.Helper(); w.settles(t, "buy-2", 2) }, changed, false},
		"a late fill, which breaks its lease": {byHand, lateFill1, changed, false},
		"a lower mode": {suspended, func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			noErr(t, "lowering the mode", modeTo(fiefs.ModeDraftOnly)(t.Context(), t, w.ledgerFixture, "fief-1", ""))
		}, changed, false},
	}
}

// lateFill1 has one more unit of buy-1 fill, past its order.
func lateFill1(t *testing.T, w *fiefApprovalWorld) {
	t.Helper()
	got, err := w.fill(t, "buy-1", w.fillOf(t, "exec-past", 1))
	noErr(t, "filling late", err)
	if len(got.Booking.Breaches) == 0 {
		t.Fatal("the late fill breaches nothing")
	}
}

// TestReapprovalIsForTheFiefTheOwnerSaw checks that an approval of a suspended fief is
// refused when anything the owner judged is another by then, and that they can ask again
// for the fief as it is (D-270, D-292).
func TestReapprovalIsForTheFiefTheOwnerSaw(t *testing.T) {
	t.Parallel()
	for name, tt := range changesSince() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newFiefApprovalWorld(t)
			tt.before(t, w)
			ask := askAgain(&fiefsapp.ReapprovalTerms{Mode: fiefs.ModeApproveEach, DrawdownLimit: kernel.NewDecimal(90, 0)})
			id, err := ask(t, w)
			noErr(t, "asking", err)
			tt.then(t, w)
			if tt.rule == "" {
				w.wantTaken(t, id)
				return
			}
			was := w.get(t, "fief-1")
			(&refusedChange{rule: tt.rule}).want(t, w, id)
			if now := w.get(t, "fief-1"); now.Version != was.Version {
				t.Errorf("the refused approval took the fief from version %d to %d", was.Version, now.Version)
			}
			id, err = ask(t, w)
			if tt.stuck {
				if err == nil {
					t.Error("the owner is asked again, want that refused")
				}
				return
			}
			noErr(t, "asking again", err)
			w.wantTaken(t, id)
		})
	}
}

// TestReapprovalSignedBeforeTheSettling has a signature that couldn't be used at first be
// followed by a settling: a second signature on the same request is refused.
func TestReapprovalSignedBeforeTheSettling(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	byHand(t, w)
	id, err := askAgain(&fiefsapp.ReapprovalTerms{})(t, w)
	noErr(t, "asking", err)
	w.sources.down = "value"
	(&refusedChange{rule: "fief_value", reason: "unvalued"}).want(t, w, id)
	w.sources.down = ""
	w.strays(t, "exec-late", true)
	(&refusedChange{rule: "changed_since"}).want(t, w, id)
	if state := w.get(t, "fief-1").Fief.State; state != fiefs.StateSuspended {
		t.Errorf("the fief is %s, want it suspended", state)
	}
}

// TestReapprovalNeedsWhatItAsksFor checks that the owner isn't asked for a reapproval that a
// rule denies already.
func TestReapprovalNeedsWhatItAsksFor(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		before func(*testing.T, *fiefApprovalWorld)
		terms  fiefsapp.ReapprovalTerms
		want   error
	}{
		"an active fief":           {openIn(fiefs.ModeAutotrade), fiefsapp.ReapprovalTerms{}, fiefs.ErrTransition},
		"a limit it is past":       {suspended, fiefsapp.ReapprovalTerms{DrawdownLimit: kernel.NewDecimal(11, 0)}, fiefs.ErrLimitNotWider},
		"sweeping, with a ceiling": {suspended, fiefsapp.ReapprovalTerms{Ceiling: zloty(t, "9000")}, fiefs.ErrInvalidFief},
		"a mode the account lacks": {suspended, fiefsapp.ReapprovalTerms{Mode: fiefs.ModeManual}, fiefs.ErrModeConnection},
		"a fill that is kept":      {func(t *testing.T, w *fiefApprovalWorld) { t.Helper(); byHand(t, w); w.strays(t, "exec-late", false) }, fiefsapp.ReapprovalTerms{}, fiefsapp.ErrFillKept},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newFiefApprovalWorld(t)
			tt.before(t, w)
			if _, err := askAgain(&tt.terms)(t, w); !errors.Is(err, tt.want) {
				t.Errorf("asking: %v, want %v", err, tt.want)
			}
			if n := one[int](t, w.ledgerFixture, "SELECT count(*) FROM identity.approvals"); n != 0 {
				t.Errorf("%d requests are stored, want none", n)
			}
		})
	}
}

// reapprovalRules are what keeps a reapproval from being taken though the fief is as the
// owner saw it.
func reapprovalRules() map[string]refusedChange {
	const kind = "reapproval"
	return map[string]refusedChange{
		"again: fallen past the limit": {kind, func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			w.sources.worth = map[fiefs.ID]kernel.Money{"fief-1": zloty(t, "4000")}
		}, "drawdown_limit", ""},
		"again: the sleeve's cash is gone": {kind, func(t *testing.T, w *fiefApprovalWorld) { t.Helper(); w.sources.cash = zloty(t, "4999") }, "sleeve_cash", ""},
		"again: the account's cash is": {kind, func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			w.sources.accountCash = map[ledger.AccountID]kernel.Money{"account-1": zloty(t, "4000")}
		}, "account_cash", ""},
		"again: a kill stands": {kind, func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			w.records(t, fiefsapp.Scope{Agent: "agent-1"})
		}, "kill", ""},
		"again: the connection isn't known": {kind, func(_ *testing.T, w *fiefApprovalWorld) {
			w.sources.accounts = []fiefs.SleeveAccount{{ID: "account-1"}}
		}, "account_connection", "unknown"},
		"again: the agent was installed again": {kind, func(t *testing.T, w *fiefApprovalWorld) { t.Helper(); w.installs(t, "uid-two", "") }, "agent_replaced", ""},
		"again: the agent runs another image": {kind, func(t *testing.T, w *fiefApprovalWorld) {
			t.Helper()
			w.installs(t, "", "registry.example/agent-1:2")
		}, "changed_since", ""},
		"again: no value now": {kind, func(_ *testing.T, w *fiefApprovalWorld) { w.sources.down = "value" }, "fief_value", "unvalued"},
	}
}

// TestWorthMayMoveUntilTheSignature checks that an approval is taken though the fief is
// worth something else by then, as long as its limit is still wider than the fall (D-267).
func TestWorthMayMoveUntilTheSignature(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	suspended(t, w)
	id, err := askAgain(&fiefsapp.ReapprovalTerms{})(t, w)
	noErr(t, "asking", err)
	w.sources.worth = map[fiefs.ID]kernel.Money{"fief-1": zloty(t, "4600")}
	w.at = w.at.Add(time.Minute)
	w.wantTaken(t, id)
	if got := w.request(t, id).State; got != identity.ApprovalUsed {
		t.Errorf("the request is %s, want it used", got)
	}
}

// TestReapprovalNamesWhatStillDiffers checks that the owner signs each confirmed difference
// that the latest comparison found, by how much, and that it keeps them from nothing.
func TestReapprovalNamesWhatStillDiffers(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	byHand(t, w)
	order := execution.Finding{
		Difference: execution.Difference{Kind: execution.DiffOverbooked, Fief: "fief-1", Intent: "buy-1", Instrument: w.in, Ledger: kernel.NewDecimal(3, 0), Broker: kernel.NewDecimal(1, 0)},
		Since:      w.at, Confirmed: true,
	}
	cash := execution.Finding{
		Difference: execution.Difference{Kind: execution.DiffMissingCash, Fief: "fief-1", Currency: zloty(t, "1").Currency(), Ledger: kernel.NewDecimal(1, 0), Broker: kernel.NewDecimal(35, -1)},
		Since:      w.at, Confirmed: true,
	}
	terms := execution.Finding{
		Difference: execution.Difference{Kind: execution.DiffOtherTerms, Fief: "fief-1", Intent: "buy-1", Instrument: w.in, Ledger: kernel.NewDecimal(3, 0), Broker: kernel.NewDecimal(0, 0)},
		Since:      w.at, Confirmed: true,
	}
	other := w.short(w.at, 3, true)
	other.Fief = "fief-2"
	w.compared(t, w.at, "", []execution.Finding{order, terms, other, w.short(w.at, 1, true), w.short(w.at.Add(time.Second), 2, false), cash})
	id, err := askAgain(&fiefsapp.ReapprovalTerms{})(t, w)
	noErr(t, "asking", err)
	isin, symbol := w.in.ISIN.String(), approvals.Quote(w.in.Symbol)
	sent, err := executionpg.New(joined(w.pool)).Intent(t.Context(), "buy-1")
	noErr(t, "the order", err)
	limit := signedAmount(sent.Intent.Limit)
	want := []approvals.Difference{
		{Kind: "missing_cash", Intent: `""`, Order: `""`, Symbol: `""`, Currency: "PLN", Short: "-2.5"},
		{Kind: "missing_units", Intent: `""`, Order: `""`, ISIN: isin, Symbol: symbol, Short: "1"},
		{Kind: "other_terms", Intent: `"buy-1"`, Order: `""`, ISIN: isin, Symbol: symbol, Units: sent.Intent.Quantity.String(), Limit: &limit},
		{Kind: "overbooked", Intent: `"buy-1"`, Order: `""`, ISIN: isin, Symbol: symbol, Short: "2"},
	}
	if diff := cmp.Diff(want, w.signedAgain(t, id).Suspension.Standing); diff != "" {
		t.Errorf("the owner signs other differences (-want +got):\n%s", diff)
	}
	w.wantTaken(t, id)
}

// TestReapprovalSaysWhenItWasCompared checks that the owner signs when the books were last
// compared with the broker in full, or that they never were, that a comparison that failed
// doesn't count, and that a later one which finds the same is no reason to ask again.
func TestReapprovalSaysWhenItWasCompared(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	suspended(t, w)
	compared := func() (fiefsapp.RequestID, string) {
		id, err := askAgain(&fiefsapp.ReapprovalTerms{})(t, w)
		noErr(t, "asking", err)
		return id, w.signedAgain(t, id).Suspension.Compared
	}
	if _, at := compared(); at != "" {
		t.Errorf("never compared: %q, want nothing", at)
	}
	first := w.at
	w.compared(t, first.Add(-time.Hour), "", nil)
	w.compared(t, first, "", nil)
	w.compared(t, first.Add(time.Minute), executionapp.FailedBroker, nil)
	id, at := compared()
	if want := first.UTC().Format(time.RFC3339); at != want {
		t.Errorf("compared at %q, want %q", at, want)
	}
	w.compared(t, first.Add(2*time.Minute), "", nil)
	w.wantTaken(t, id)
}

// TestReapprovalKnowsEveryDifference checks that the format has a word for each kind of
// difference that may name a fief.
func TestReapprovalKnowsEveryDifference(t *testing.T) {
	t.Parallel()
	var want []string
	for _, k := range execution.DifferenceKinds() {
		// These are of the account itself and leave every fief whole.
		if k != execution.DiffOtherUnits && k != execution.DiffOtherCash && k != execution.DiffDirectOrder {
			want = append(want, string(k))
		}
	}
	if diff := cmp.Diff(want, approvals.DifferenceKinds()); diff != "" {
		t.Errorf("the kinds of difference (-want +got):\n%s", diff)
	}
}

// TestReapprovalTooLongToSign checks that asking fails by a rule of its own when what the
// owner settled by hand doesn't fit in one approval, and that nothing is put before them.
func TestReapprovalTooLongToSign(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	byHand(t, w)
	w.strays(t, fiefs.FillID(strings.Repeat("a", approvals.MaxListing)), true)
	_, err := askAgain(&fiefsapp.ReapprovalTerms{})(t, w)
	if rule, denied := fiefsapp.RefusalOf(err); !errors.Is(err, fiefsapp.ErrTooMuchByHand) || !denied || rule.Rule != "too_much_by_hand" || rule.Reason != "" {
		t.Errorf("asking: %v, by %+v", err, rule)
	}
	if n := one[int](t, w.ledgerFixture, "SELECT count(*) FROM identity.approvals"); n != 0 {
		t.Errorf("%d requests are stored, want none", n)
	}
}

// TestReapprovalAsksForTheKillsFirst has a change that already read the kills go on to lock
// the fief while a kill waits for it and the owner asks for the same fief. Asking takes the
// kills' locks before the fief's, as every change does, so the first change gets the fief.
// The other way round the three would wait for each other.
func TestReapprovalAsksForTheKillsFirst(t *testing.T) {
	t.Parallel()
	w := newFiefApprovalWorld(t)
	suspended(t, w)
	const waiting = "SELECT count(*) = %d FROM pg_locks WHERE locktype = 'advisory' AND NOT granted AND database = (SELECT oid FROM pg_database WHERE datname = current_database())"
	tx, err := w.pool.Begin(t.Context())
	noErr(t, "opening a transaction", err)
	// It waits for less than PostgreSQL lets a deadlock last before it breaks it.
	_, err = tx.Exec(t.Context(), "SET LOCAL lock_timeout = '500ms'")
	noErr(t, "setting how long it waits", err)
	db := joined(w.pool)
	change, within := fiefspg.New(db), db.Join(t.Context(), tx)
	_, err = change.KillsOver(within, "fief-1")
	noErr(t, "reading the kills", err)
	var killed, asked error
	var both sync.WaitGroup
	both.Go(func() { _, killed = w.ledger.Kill(t.Context(), fiefsapp.Scope{}, ownerSessionID) })
	w.until(t, fmt.Sprintf(waiting, 1))
	both.Go(func() { _, asked = askAgain(&fiefsapp.ReapprovalTerms{})(t, w) })
	w.until(t, fmt.Sprintf(waiting, 2))
	if _, err = change.Lock(within, "fief-1"); err != nil {
		t.Errorf("locking the fief after the kills: %v", err)
	}
	noErr(t, "ending it", tx.Rollback(t.Context()))
	both.Wait()
	noErr(t, "killing", killed)
	if !errors.Is(asked, fiefsapp.ErrKilled) {
		t.Errorf("asking under the kill: %v, want ErrKilled", asked)
	}
}
