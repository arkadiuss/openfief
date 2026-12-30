package attention_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/attention"
)

// t0 and t1 return the times of the changes the tests make.
func t0() time.Time { return time.Date(2026, 3, 2, 10, 0, 0, 0, time.UTC) }

func t1() time.Time { return time.Date(2026, 3, 3, 10, 0, 0, 0, time.UTC) }

// itemIn returns an item of kind whose history ends in state and reason,
// with detail "d".
func itemIn(kind attention.Kind, state attention.State, reason attention.Reason) *attention.Item {
	return &attention.Item{ID: 7, Kind: kind, Subject: "s", Changes: []attention.Change{
		{Seq: 1, State: attention.StateOpen, Reason: attention.ReasonRaised, Detail: "first", At: t0()},
		{Seq: 2, State: state, Reason: reason, Detail: "d", At: t0()},
	}}
}

func TestObserve(t *testing.T) {
	t.Parallel()
	const kind = attention.KindPriceCheckFlagged
	tests := []struct {
		name    string
		item    *attention.Item
		present bool
		detail  string
		want    attention.Change
		wantOK  bool
	}{
		{
			name: "new condition raises an item", present: true, detail: "d",
			want: attention.Change{Seq: 1, State: attention.StateOpen, Reason: attention.ReasonRaised, Detail: "d", At: t1()}, wantOK: true,
		},
		{name: "nothing found and no item changes nothing"},
		{name: "open item with the same detail stays", item: itemIn(kind, attention.StateOpen, attention.ReasonChanged), present: true, detail: "d"},
		{
			name: "open item with another detail changes", item: itemIn(kind, attention.StateOpen, attention.ReasonChanged), present: true, detail: "e",
			want: attention.Change{Seq: 3, State: attention.StateOpen, Reason: attention.ReasonChanged, Detail: "e", At: t1()}, wantOK: true,
		},
		{name: "acknowledged item with the same detail stays", item: itemIn(kind, attention.StateAcknowledged, attention.ReasonAcknowledged), present: true, detail: "d"},
		{
			name: "acknowledged item with another detail opens again", item: itemIn(kind, attention.StateAcknowledged, attention.ReasonAcknowledged), present: true, detail: "e",
			want: attention.Change{Seq: 3, State: attention.StateOpen, Reason: attention.ReasonChanged, Detail: "e", At: t1()}, wantOK: true,
		},
		{
			name: "open item clears", item: itemIn(kind, attention.StateOpen, attention.ReasonChanged),
			want: attention.Change{Seq: 3, State: attention.StateResolved, Reason: attention.ReasonCleared, Detail: "d", At: t1()}, wantOK: true,
		},
		{
			name: "acknowledged item clears", item: itemIn(kind, attention.StateAcknowledged, attention.ReasonAcknowledged),
			want: attention.Change{Seq: 3, State: attention.StateResolved, Reason: attention.ReasonCleared, Detail: "d", At: t1()}, wantOK: true,
		},
		{
			name: "cleared item comes back", item: itemIn(kind, attention.StateResolved, attention.ReasonCleared), present: true, detail: "d",
			want: attention.Change{Seq: 3, State: attention.StateOpen, Reason: attention.ReasonReopened, Detail: "d", At: t1()}, wantOK: true,
		},
		{name: "resolved item stays resolved while not found", item: itemIn(kind, attention.StateResolved, attention.ReasonCleared)},
		{name: "owner-resolved item with the same detail stays resolved", item: itemIn(kind, attention.StateResolved, attention.ReasonResolved), present: true, detail: "d"},
		{
			name: "owner-resolved item with another detail reopens", item: itemIn(kind, attention.StateResolved, attention.ReasonResolved), present: true, detail: "e",
			want: attention.Change{Seq: 3, State: attention.StateOpen, Reason: attention.ReasonReopened, Detail: "e", At: t1()}, wantOK: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cond := attention.Condition{Kind: kind, Subject: "s", Detail: tt.detail}
			got, ok := attention.Observe(tt.item, &cond, tt.present, t1())
			if ok != tt.wantOK {
				t.Fatalf("Observe ok = %v, want %v", ok, tt.wantOK)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Observe (-want +got):\n%s", diff)
			}
		})
	}
}

// TestObserveCount checks that a condition with a count opens its acknowledged
// item again only for a larger one, wherever else the detail differs, and
// changes an open or owner-resolved item as any other condition does.
func TestObserveCount(t *testing.T) {
	t.Parallel()
	const kind = attention.KindPricesMissing
	for _, tt := range []struct {
		name   string
		state  attention.State
		reason attention.Reason
		before string
		count  int
		part   int
		want   attention.State
	}{
		{name: "acknowledged, as many and no more of the part", state: attention.StateAcknowledged, reason: attention.ReasonAcknowledged, before: "9 missing (3 held)", count: 9, part: 3},
		{name: "acknowledged, as many and more of the part", state: attention.StateAcknowledged, reason: attention.ReasonAcknowledged, before: "9 missing (3 held)", count: 9, part: 4, want: attention.StateOpen},
		{name: "acknowledged before the part was counted", state: attention.StateAcknowledged, reason: attention.ReasonAcknowledged, before: "9 missing", count: 9, part: 1, want: attention.StateOpen},
		{name: "acknowledged, the same count in other words", state: attention.StateAcknowledged, reason: attention.ReasonAcknowledged, before: "9 were missing", count: 9},
		{name: "acknowledged, a smaller one", state: attention.StateAcknowledged, reason: attention.ReasonAcknowledged, before: "9 missing", count: 8},
		{name: "acknowledged, a larger one with more digits", state: attention.StateAcknowledged, reason: attention.ReasonAcknowledged, before: "9 missing", count: 10, want: attention.StateOpen},
		{name: "acknowledged with a detail that has no count", state: attention.StateAcknowledged, reason: attention.ReasonAcknowledged, before: "some missing", count: 1, want: attention.StateOpen},
		{name: "open, a smaller one", state: attention.StateOpen, reason: attention.ReasonRaised, before: "9 missing", count: 8, want: attention.StateOpen},
		{name: "resolved by the owner, a smaller one", state: attention.StateResolved, reason: attention.ReasonResolved, before: "9 missing", count: 8, want: attention.StateOpen},
		{name: "cleared, a smaller one", state: attention.StateResolved, reason: attention.ReasonCleared, before: "9 missing", count: 8, want: attention.StateOpen},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			item := itemIn(kind, tt.state, tt.reason)
			item.Changes[1].Detail = tt.before
			detail := strconv.Itoa(tt.count) + " missing"
			if tt.part > 0 {
				detail += " (" + strconv.Itoa(tt.part) + " held)"
			}
			got, ok := attention.Observe(item, &attention.Condition{Kind: kind, Subject: "s", Detail: detail, Count: tt.count, Part: tt.part}, true, t1())
			if ok != (tt.want != 0) || got.State != tt.want || (ok && got.Detail != detail) {
				t.Errorf("Observe = %+v, %v; want state %v", got, ok, tt.want)
			}
		})
	}
}

func TestReconcile(t *testing.T) {
	t.Parallel()
	const kind = attention.KindBrokerAccountUnmapped
	stored := []attention.Item{
		{ID: 1, Kind: kind, Subject: "ibkr/a", Changes: []attention.Change{{Seq: 1, State: attention.StateOpen, Reason: attention.ReasonRaised, At: t0()}}},
		{ID: 2, Kind: kind, Subject: "ibkr/b", Changes: []attention.Change{{Seq: 1, State: attention.StateOpen, Reason: attention.ReasonRaised, At: t0()}}},
	}
	tests := []struct {
		name    string
		conds   []attention.Condition
		want    []attention.Step
		wantErr error
	}{
		{
			name:  "one stays, one clears, one is raised, in subject order",
			conds: []attention.Condition{{Kind: kind, Subject: "ibkr/c"}, {Kind: kind, Subject: "ibkr/a"}},
			want: []attention.Step{
				{Kind: kind, Subject: "ibkr/b", ItemID: 2, Change: attention.Change{Seq: 2, State: attention.StateResolved, Reason: attention.ReasonCleared, At: t1()}},
				{Kind: kind, Subject: "ibkr/c", Change: attention.Change{Seq: 1, State: attention.StateOpen, Reason: attention.ReasonRaised, At: t1()}},
			},
		},
		{name: "same conditions change nothing", conds: []attention.Condition{{Kind: kind, Subject: "ibkr/a"}, {Kind: kind, Subject: "ibkr/b"}}},
		{name: "a repeated subject is refused", conds: []attention.Condition{{Kind: kind, Subject: "x"}, {Kind: kind, Subject: "x"}}, wantErr: attention.ErrInvalidCondition},
		{name: "another kind is refused", conds: []attention.Condition{{Kind: attention.KindTickerUnconfirmed, Subject: "x"}}, wantErr: attention.ErrInvalidCondition},
		{name: "an empty subject is refused", conds: []attention.Condition{{Kind: kind}}, wantErr: attention.ErrInvalidCondition},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := attention.Reconcile(kind, stored, tt.conds, t1())
			if diff := cmp.Diff(tt.wantErr, err, cmpopts.EquateErrors()); diff != "" {
				t.Fatalf("Reconcile error (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Reconcile (-want +got):\n%s", diff)
			}
		})
	}
}

func TestStepsAfter(t *testing.T) {
	t.Parallel()
	const kind = attention.KindCashCheckpointMismatch
	step := func(subject string, id int64, seq int) attention.Step {
		return attention.Step{Kind: kind, Subject: subject, ItemID: id, Change: attention.Change{Seq: seq, State: attention.StateOpen, At: t1()}}
	}
	seen := []attention.Item{{ID: 1, Kind: kind, Subject: "a", Changes: []attention.Change{{Seq: 1, State: attention.StateOpen, At: t0()}}}}
	tests := []struct {
		name  string
		steps []attention.Step
		want  []attention.Step
	}{
		{name: "an unchanged item's step stays", steps: []attention.Step{step("a", 1, 2)}, want: []attention.Step{step("a", 1, 2)}},
		{name: "a new item's step stays", steps: []attention.Step{step("b", 0, 1)}, want: []attention.Step{step("b", 0, 1)}},
		{name: "a step on an item changed since goes", steps: []attention.Step{step("a", 1, 3), step("b", 0, 1)}, want: []attention.Step{step("b", 0, 1)}},
		{name: "a step on an item raised since goes", steps: []attention.Step{step("b", 2, 2)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, attention.StepsAfter(seen, tt.steps)); diff != "" {
				t.Errorf("StepsAfter (-want +got):\n%s", diff)
			}
		})
	}
}

func TestOwnerActions(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		resolve bool
		item    *attention.Item
		want    attention.Change
		wantOK  bool
		wantErr error
	}{
		{
			name: "acknowledging an open item", item: itemIn(attention.KindSettingMissing, attention.StateOpen, attention.ReasonRaised),
			want: attention.Change{Seq: 3, State: attention.StateAcknowledged, Reason: attention.ReasonAcknowledged, Detail: "d", At: t1()}, wantOK: true,
		},
		{name: "acknowledging again changes nothing", item: itemIn(attention.KindSettingMissing, attention.StateAcknowledged, attention.ReasonAcknowledged)},
		{name: "acknowledging a resolved item is refused", item: itemIn(attention.KindSettingMissing, attention.StateResolved, attention.ReasonCleared), wantErr: attention.ErrInvalidTransition},
		{
			name: "resolving an acknowledged flagged assertion", resolve: true, item: itemIn(attention.KindAssertionFlagged, attention.StateAcknowledged, attention.ReasonAcknowledged),
			want: attention.Change{Seq: 3, State: attention.StateResolved, Reason: attention.ReasonResolved, Detail: "d", At: t1()}, wantOK: true,
		},
		{name: "resolving import problems again changes nothing", resolve: true, item: itemIn(attention.KindImportProblems, attention.StateResolved, attention.ReasonResolved)},
		{name: "resolving an unmapped broker account by hand is refused", resolve: true, item: itemIn(attention.KindBrokerAccountUnmapped, attention.StateOpen, attention.ReasonRaised), wantErr: attention.ErrNotOwnerResolvable},
		{name: "resolving an item with no history is refused", resolve: true, item: &attention.Item{Kind: attention.KindImportProblems}, wantErr: attention.ErrInvalidTransition},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			action := attention.Acknowledge
			if tt.resolve {
				action = attention.Resolve
			}
			got, ok, err := action(tt.item, t1())
			if diff := cmp.Diff(tt.wantErr, err, cmpopts.EquateErrors()); diff != "" {
				t.Fatalf("error (-want +got):\n%s", diff)
			}
			if ok != tt.wantOK {
				t.Errorf("ok = %v, want %v", ok, tt.wantOK)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("change (-want +got):\n%s", diff)
			}
		})
	}
}

func TestConditionValidate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		cond attention.Condition
		want error
	}{
		{name: "valid", cond: attention.Condition{Kind: "instrument-unclassified", Subject: "x", Detail: "y"}},
		{name: "kind with capitals", cond: attention.Condition{Kind: "Price", Subject: "x"}, want: attention.ErrInvalidCondition},
		{name: "kind with a trailing hyphen", cond: attention.Condition{Kind: "price-", Subject: "x"}, want: attention.ErrInvalidCondition},
		{name: "subject too long", cond: attention.Condition{Kind: "k", Subject: strings.Repeat("x", attention.MaxSubjectLen+1)}, want: attention.ErrInvalidCondition},
		{name: "detail too long", cond: attention.Condition{Kind: "k", Subject: "x", Detail: strings.Repeat("x", attention.MaxDetailLen+1)}, want: attention.ErrInvalidCondition},
		{name: "a count its detail starts with", cond: attention.Condition{Kind: "k", Subject: "x", Detail: "5 of them", Count: 5}},
		{name: "a count its detail doesn't start with", cond: attention.Condition{Kind: "k", Subject: "x", Detail: "50 of them", Count: 5}, want: attention.ErrInvalidCondition},
		{name: "a part its detail has", cond: attention.Condition{Kind: "k", Subject: "x", Detail: "5 of them (2 held)", Count: 5, Part: 2}},
		{name: "a part its detail doesn't have", cond: attention.Condition{Kind: "k", Subject: "x", Detail: "5 of them", Count: 5, Part: 2}, want: attention.ErrInvalidCondition},
		{name: "a part of no count", cond: attention.Condition{Kind: "k", Subject: "x", Detail: "5 of them (2 held)", Part: 2}, want: attention.ErrInvalidCondition},
		{name: "a part above the count", cond: attention.Condition{Kind: "k", Subject: "x", Detail: "5 of them (6 held)", Count: 5, Part: 6}, want: attention.ErrInvalidCondition},
		{name: "a count and no detail", cond: attention.Condition{Kind: "k", Subject: "x", Count: 5}, want: attention.ErrInvalidCondition},
		{name: "a negative count", cond: attention.Condition{Kind: "k", Subject: "x", Detail: "-5 of them", Count: -5}, want: attention.ErrInvalidCondition},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(tt.want, tt.cond.Validate(), cmpopts.EquateErrors()); diff != "" {
				t.Errorf("Validate (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNames(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "open", got: attention.StateOpen.String(), want: "open"},
		{name: "acknowledged", got: attention.StateAcknowledged.String(), want: "acknowledged"},
		{name: "resolved", got: attention.StateResolved.String(), want: "resolved"},
		{name: "invalid state", got: attention.State(0).String(), want: "State(0)"},
		{name: "raised", got: attention.ReasonRaised.String(), want: "raised"},
		{name: "changed", got: attention.ReasonChanged.String(), want: "changed"},
		{name: "reopened", got: attention.ReasonReopened.String(), want: "reopened"},
		{name: "cleared", got: attention.ReasonCleared.String(), want: "cleared"},
		{name: "acknowledged reason", got: attention.ReasonAcknowledged.String(), want: "acknowledged"},
		{name: "resolved reason", got: attention.ReasonResolved.String(), want: "resolved"},
		{name: "invalid reason", got: attention.Reason(0).String(), want: "Reason(0)"},
		{name: "acknowledging is the owner's", got: strconv.FormatBool(attention.ReasonAcknowledged.ByOwner()), want: "true"},
		{name: "resolving is the owner's", got: strconv.FormatBool(attention.ReasonResolved.ByOwner()), want: "true"},
		{name: "clearing is a check's", got: strconv.FormatBool(attention.ReasonCleared.ByOwner()), want: "false"},
		{name: "item without history has no state", got: (&attention.Item{}).State().String(), want: "State(0)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if tt.got != tt.want {
				t.Errorf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}

// TestObserveLoading follows an item about data that is still loading: found
// again it stays acknowledged, it opens again as the same item once the data
// isn't loading any more and is still missing, but, acknowledged as missing, not
// because the data loads now, and when it clears its last
// change still says what it was about.
func TestObserveLoading(t *testing.T) {
	t.Parallel()
	const kind = attention.Kind("market-data-gap")
	loading := attention.Condition{Kind: kind, Subject: "s", Detail: "d", Loading: true}
	it := attention.Item{Kind: kind, Subject: "s"}
	see := func(cond attention.Condition, present, wantOK bool) {
		t.Helper()
		ch, ok := attention.Observe(&it, &cond, present, t0())
		if ok != wantOK {
			t.Fatalf("Observe(%+v, %t) after %+v: changed = %t, want %t", cond, present, it.Current(), ok, wantOK)
		}
		if ok {
			it.Changes = append(it.Changes, ch)
		}
	}
	see(loading, true, true)
	ack, _, err := attention.Acknowledge(&it, t0())
	if err != nil {
		t.Fatalf("Acknowledge: %v", err)
	}
	it.Changes = append(it.Changes, ack)
	see(loading, true, false)
	cleared, ok := attention.Observe(&it, &loading, false, t1())
	want := attention.Change{Seq: 3, State: attention.StateResolved, Reason: attention.ReasonCleared, Detail: "d", Loading: true, At: t1()}
	if diff := cmp.Diff(want, cleared); diff != "" || !ok {
		t.Errorf("cleared while loading (-want +got):\n%s", diff)
	}
	stopped := loading
	stopped.Loading = false
	see(stopped, true, true)
	want = attention.Change{Seq: 3, State: attention.StateOpen, Reason: attention.ReasonChanged, Detail: "d", At: t0()}
	if diff := cmp.Diff(want, it.Current()); diff != "" {
		t.Errorf("no longer loading (-want +got):\n%s", diff)
	}
	ack, _, err = attention.Acknowledge(&it, t0())
	if err != nil {
		t.Fatalf("Acknowledge: %v", err)
	}
	it.Changes = append(it.Changes, ack)
	see(loading, true, false)
}
