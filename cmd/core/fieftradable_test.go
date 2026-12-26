package main

import (
	"log/slog"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/ledger"
	"github.com/arkadiuss/openfief/internal/valuation"
	"github.com/arkadiuss/openfief/internal/views"
)

// TestTradableInstruments follows a fief from its proposal to its end: what it may trade is
// what its latest rule set lists, from its approval until it is closed or revoked, and never
// what a fief lists that waits for the owner (D-93, D-240).
func TestTradableInstruments(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	want := func(when string, instruments ...ledger.Instrument) {
		t.Helper()
		got, err := f.store.TradableInstruments(t.Context())
		noErr(t, "reading what fiefs may trade", err)
		if diff := cmp.Diff(instruments, got, asViews(), cmpopts.EquateEmpty()); diff != "" {
			t.Errorf("%s (-want +got):\n%s", when, diff)
		}
	}
	other := ledger.Instrument{ISIN: f.in.ISIN, Symbol: f.in.Symbol + "2"}
	f.propose(t, "fief-2", "1000")
	want("with a proposed fief")
	f.approved(t, "fief-1", "agent-1", "sleeve-1")
	want("approved", f.in)
	noErr(t, "activating", f.fiefs.Activate(t.Context(), "fief-1"))
	wider := f.rules(t, func(s *fiefs.RuleSpec) { s.Instruments = []ledger.Instrument{f.in, other} })
	noErr(t, "changing the rules", f.fiefs.ChangeRules(t.Context(), "fief-1", seen(1, wider), newApproval()))
	want("with one more on its list", f.in, other)
	narrower := f.rules(t, func(s *fiefs.RuleSpec) { s.Instruments = []ledger.Instrument{other} })
	noErr(t, "tightening the rules", f.fiefs.TightenRules(t.Context(), "fief-1", seen(2, narrower), ownerSessionID))
	want("with one less on its list", other)
	f.open(t, "fief-3", "1000", fiefs.ModeAutotrade)
	want("with an active fief", f.in, other)
	_, err := f.ledger.Kill(t.Context(), fiefsapp.Scope{Agent: "agent-1"}, ownerSessionID)
	noErr(t, "killing the agent", err)
	want("suspended", f.in, other)
	_, err = f.ledger.Revoke(t.Context(), "fief-3", ownerSessionID)
	noErr(t, "revoking", err)
	want("one revoked", other)
	f.byHand = true
	f.exec(t, "UPDATE fiefs.fief SET state = 'closed', suspension = '' WHERE fief_id = 'fief-1'")
	want("the other closed")
}

// TestAVoidedListIsNotTradable voids the approval that gave a fief its list and approves
// the fief again without one: the old list isn't asked for.
func TestAVoidedListIsNotTradable(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.approved(t, "fief-1", "agent-1", "sleeve-1")
	_, err := f.fiefs.VoidApprovals(t.Context(), []fiefs.ID{"fief-1"})
	noErr(t, "voiding", err)
	noErr(t, "approving without rules", f.fiefs.Approve(t.Context(), "fief-1", terms(fiefs.ModeAutotrade)))
	got, err := f.store.TradableInstruments(t.Context())
	if err != nil || len(got) != 0 {
		t.Errorf("a voided list gives %v, %v; want none", got, err)
	}
}

// TestAFiefsPageHasWhatItMayTrade checks that a fief's page has its instruments, each with
// whether a recent close of it is stored, and a proposed fief's none.
func TestAFiefsPageHasWhatItMayTrade(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	other := ledger.Instrument{ISIN: f.in.ISIN, Symbol: f.in.Symbol + "2"}
	f.openWith(t, func(s *fiefs.RuleSpec) { s.Instruments = []ledger.Instrument{f.in, other} })
	f.propose(t, "fief-2", "1000")
	pages := f.pages()
	pages.closes = pricedCloses{prices: pricesOf{instrument: f.in.String(), prices: []valuation.Price{{Date: pages.today().AddDays(-tradablePriceDays)}}}}
	got, err := pages.Fief(t.Context(), "fief-1")
	noErr(t, "reading the page", err)
	if diff := cmp.Diff([]views.FiefTradable{{Instrument: f.in, Priced: true}, {Instrument: other}}, got.Tradable, asViews()); diff != "" {
		t.Errorf("what it may trade (-want +got):\n%s", diff)
	}
	if got, err = pages.Fief(t.Context(), "fief-2"); err != nil || got.Tradable != nil {
		t.Errorf("a proposed fief may trade %v, %v; want nothing", got.Tradable, err)
	}
}

// TestInstrumentsOfARequestedFiefArePriced follows the request to approve a new fief: what the
// fief would trade is asked prices for while the owner can still answer, and never before they
// were asked, once they denied it or once it ran out (D-93). A request that can't be read
// keeps no other from its prices.
func TestInstrumentsOfARequestedFiefArePriced(t *testing.T) {
	t.Parallel()
	for name, ends := range map[string]func(t *testing.T, w *fiefApprovalWorld, id fiefsapp.RequestID) []ledger.Instrument{
		"it waits": func(_ *testing.T, w *fiefApprovalWorld, _ fiefsapp.RequestID) []ledger.Instrument {
			return []ledger.Instrument{w.in}
		},
		"approved": func(t *testing.T, w *fiefApprovalWorld, id fiefsapp.RequestID) []ledger.Instrument { //nolint:thelper // a case
			_, err := w.approve(t, id)
			noErr(t, "approving", err)
			return []ledger.Instrument{w.in}
		},
		"denied": func(t *testing.T, w *fiefApprovalWorld, id fiefsapp.RequestID) []ledger.Instrument { //nolint:thelper // a case
			_, err := w.auth.DenyApproval(t.Context(), localUI, w.session, identity.ApprovalID(id))
			noErr(t, "denying", err)
			return nil
		},
		"run out": func(_ *testing.T, w *fiefApprovalWorld, _ fiefsapp.RequestID) []ledger.Instrument {
			w.at = w.at.Add(fiefApprovalLifetime)
			return nil
		},
		"unreadable": func(t *testing.T, w *fiefApprovalWorld, id fiefsapp.RequestID) []ledger.Instrument { //nolint:thelper // a case
			w.exec(t, "ALTER TABLE identity.approvals DISABLE TRIGGER USER", "UPDATE identity.approvals SET content = '{}' WHERE id = '"+string(id)+"'")
			return nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newFiefApprovalWorld(t)
			prices := newPricedForFiefs(w.pool, func() time.Time { return w.at }, slog.New(slog.DiscardHandler))
			want := func(when string, instruments []ledger.Instrument) {
				t.Helper()
				got, err := prices.TradableInstruments(t.Context())
				noErr(t, "reading what to price", err)
				if diff := cmp.Diff(instruments, got, asViews(), cmpopts.EquateEmpty()); diff != "" {
					t.Errorf("%s (-want +got):\n%s", when, diff)
				}
			}
			w.proposeFor(t)
			want("proposed", nil)
			id, err := askNew(fiefTerms(1))(t, w)
			noErr(t, "asking", err)
			want("asked", []ledger.Instrument{w.in})
			want(name, ends(t, w, id))
		})
	}
}
