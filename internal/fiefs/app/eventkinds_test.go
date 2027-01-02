package app_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
)

// kindTexts are the texts of every kind of event. The audit log's entries are made of them and
// the notes of orders placed by hand store them, so none may change.
func kindTexts() []string {
	return []string{
		"breach.fee_not_checked",
		"breach.fee_past_reservation",
		"breach.past_fee_rule",
		"breach.past_fee_schedule",
		"breach.past_holdings",
		"breach.past_lease",
		"breach.past_limit",
		"breach.past_order",
		"breach.past_reservation",
		"broker_event.refused",
		"broker_event.unreadable",
		"by_hand.day_corrected",
		"by_hand.held",
		"by_hand.import_changed",
		"by_hand.missing",
		"by_hand.not_the_order",
		"by_hand.the_order",
		"by_hand.the_order_late",
		"direct_trade.booked",
		"fief.activate",
		"fief.agent_upgraded",
		"fief.approve",
		"fief.change_lease",
		"fief.change_mode",
		"fief.change_rules",
		"fief.change_settings",
		"fief.close",
		"fief.expire",
		"fief.hand_over",
		"fief.propose",
		"fief.reapprove",
		"fief.reject",
		"fief.revoke",
		"fief.suspend",
		"fief.void_approval",
		"fief.withdraw",
		"fill.booked",
		"fill.execution_id_taken",
		"fill.fee_not_bookable",
		"fill.invalid_order",
		"fill.no_time",
		"fill.other_account",
		"fill.other_figures",
		"fill.outside_fief",
		"fill.unexplained",
		"fill.unknown_intent",
		"fill.unreadable",
		"flow.valued",
		"intent.awaiting_approval",
		"intent.rejected",
		"intent.released",
		"intent.reserved",
		"intent.routed",
		"kept_fill.booked_outside",
		"kept_fill.not_the_fiefs",
		"kill.cleared",
		"kill.recorded",
		"kill.stands",
		"order.cancel_requested",
		"order.cancelled",
		"order.committed",
		"order.corrected",
		"order.ended_by_list",
		"order.filled",
		"order.partially_filled",
		"order.reconciled",
		"order.sending",
		"order.settled_at_booked",
		"order.settled_by_owner",
		"order.working",
		"placement.unknown",
		"reconciliation.direct_order",
		"reconciliation.duplicate_order",
		"reconciliation.missing_cash",
		"reconciliation.missing_fill",
		"reconciliation.missing_units",
		"reconciliation.other_cash",
		"reconciliation.other_terms",
		"reconciliation.other_units",
		"reconciliation.overbooked",
		"reconciliation.still_open",
		"reconciliation.unknown_order",
		"reconciliation.unreported_end",
		"reconciliation.unreported_fill",
	}
}

// declaredKinds returns the texts of the constants of type EventKind, as the file declares them.
func declaredKinds(t *testing.T) []string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "eventkinds.go", nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("reading the declarations: %v", err)
	}
	var out []string
	ast.Inspect(f, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if !ok {
			return true
		}
		if id, ok := spec.Type.(*ast.Ident); !ok || id.Name != "EventKind" {
			return true
		}
		for _, v := range spec.Values {
			lit, ok := v.(*ast.BasicLit)
			if !ok {
				t.Fatalf("a kind that is no literal: %v", v)
			}
			text, err := strconv.Unquote(lit.Value)
			if err != nil {
				t.Fatalf("a kind's text: %v", err)
			}
			out = append(out, text)
		}
		return true
	})
	slices.Sort(out)
	return out
}

// TestEventKinds checks that the declared kinds are the listed texts, each once, and that every
// one has a subject and a word that make up its text.
func TestEventKinds(t *testing.T) {
	t.Parallel()
	all := make([]string, 0, len(fiefsapp.Kinds()))
	for _, k := range fiefsapp.Kinds() {
		all = append(all, string(k))
		if got := string(k.Subject()) + "." + k.Word(); got != string(k) {
			t.Errorf("the subject and the word of %s make %s", k, got)
		}
		subject, _, _ := strings.Cut(string(k), ".")
		if string(k.Subject()) != subject {
			t.Errorf("%s is of %q", k, k.Subject())
		}
		if got := k.OfFief(); got != (subject == "fief") {
			t.Errorf("%s of a fief: %t", k, got)
		}
		if got := k.OfIntentOrOrder(); got != (subject == "intent" || subject == "order") {
			t.Errorf("%s of an intent or an order: %t", k, got)
		}
	}
	if diff := cmp.Diff(kindTexts(), all); diff != "" {
		t.Errorf("the kinds (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(kindTexts(), declaredKinds(t)); diff != "" {
		t.Errorf("the declared kinds (-want +got):\n%s", diff)
	}
}

// TestUnknownEventKind checks that a kind nobody declared is of nothing.
func TestUnknownEventKind(t *testing.T) {
	t.Parallel()
	for _, k := range []fiefsapp.EventKind{"", "fief", "fief.", "fief.unheard_of", "intent.submitted", "order.filled.twice"} {
		if k.Subject() != "" || k.Word() != "" || k.OfFief() || k.OfIntentOrOrder() {
			t.Errorf("%q is of %q, %q", k, k.Subject(), k.Word())
		}
	}
}

// TestEveryFiefEventHasItsKind checks that each event of the lifecycle, and the change of the
// rule set, is told as its own kind.
func TestEveryFiefEventHasItsKind(t *testing.T) {
	t.Parallel()
	for _, e := range append(fiefs.Events(), fiefsapp.EventChangeRules) {
		if got := fiefsapp.KindOfFiefEvent(e); string(got) != "fief."+string(e) {
			t.Errorf("the kind of %s is %q", e, got)
		}
	}
	if got := fiefsapp.KindOfFiefEvent("unheard_of"); got != "" {
		t.Errorf("an unknown event has the kind %q", got)
	}
}
