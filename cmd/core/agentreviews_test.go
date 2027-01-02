package main

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	"github.com/arkadiuss/openfief/internal/execution"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	"github.com/arkadiuss/openfief/internal/orchestration/runnertest"
	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
)

// aReview is a review that the contract allows, with words that no log line may have.
func aReview(nearest string) *agentv1.Review {
	return &agentv1.Review{
		ThesisHolds: agentv1.ThesisHolds_THESIS_HOLDS_UNSURE, NearestInvalidation: nearest,
		Changes:    []*agentv1.ReviewChange{{Change: "A secretchange.", Sources: []string{"a secretsource"}}},
		Holdings:   []*agentv1.ReviewHolding{{Instrument: &agentv1.Instrument{Isin: "PL0000000011", Symbol: "AAA"}, Reason: "A secretreason."}},
		Intentions: []*agentv1.ReviewIntention{{Intention: "A secretintention.", WaitsFor: "A secretprice."}},
		LooksAgain: "2026-11-09",
	}
}

func (a *awakeAgent) writes(t *testing.T, r *agentv1.Review) error {
	t.Helper()
	_, err := a.core.WriteReview(t.Context(), connect.NewRequest(&agentv1.WriteReviewRequest{WakeId: a.wake, Review: r}))
	return err //nolint:wrapcheck // the tests look at the code
}

// lastReview is what GetWake says the agent wrote last.
func (a *awakeAgent) lastReview(t *testing.T) *agentv1.WrittenReview {
	t.Helper()
	got, err := a.core.GetWake(t.Context(), connect.NewRequest(&agentv1.GetWakeRequest{WakeId: a.wake}))
	noErr(t, "reading the wake", err)
	return got.Msg.GetLastReview()
}

// wakesAgain ends the agent's wake and wakes it once more for something that happened.
func (a *awakeAgent) wakesAgain(t *testing.T) {
	t.Helper()
	a.sleep()
	noErr(t, "an event", a.wakes.Receive(t.Context(), orchestration.Event{Fief: "fief-1", Kind: orchestration.EventNewsTrigger, Ref: "news-1"}))
	awake, done, ended := make(chan string, 1), make(chan struct{}), make(chan struct{})
	runner := &runnertest.Runner{}
	runner.OnRun(func(ctx context.Context, w *orchestrationapp.Wake) error {
		awake <- string(w.Name)
		select {
		case <-done:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	a.wakes.Runner = runner
	noErr(t, "looking at the fief", a.wakes.Consider(t.Context(), "fief-1"))
	open, err := a.wakes.Store.OpenWake(t.Context(), "fief-1")
	noErr(t, "the wake", err)
	go func() {
		defer close(ended)
		_, _ = a.wakes.Run(context.WithoutCancel(t.Context()), open.ID) //nolint:errcheck // the tests look at the wake
	}()
	a.wake = <-awake
	t.Cleanup(sync.OnceFunc(func() { close(done); <-ended }))
}

// TestAnAgentWritesItsReview has the fief's agent write a review in its wake, which the core keeps
// with the wake and the thesis version, enters in the audit log without a word of it and hands
// the agent at its next wake.
func TestAnAgentWritesItsReview(t *testing.T) {
	t.Parallel()
	a := wakesAnAgent(t)
	if got := a.lastReview(t); got != nil {
		t.Fatalf("a review before the first one: %v", got)
	}
	first := aReview("A secretcondition.")
	noErr(t, "writing the review", a.writes(t, first))
	noErr(t, "writing the same one again", a.writes(t, first))
	if err := a.writes(t, aReview("Another one.")); connect.CodeOf(err) != connect.CodeAlreadyExists {
		t.Errorf("another review of the wake: %v, want it to exist already", err)
	}
	a.wantReviewEntry(t)

	a.wakesAgain(t)
	got := a.lastReview(t)
	if !proto.Equal(got.GetReview(), first) || got.GetThesisVersion() != 1 || got.GetWrittenAt() == nil {
		t.Errorf("the next wake is told of %v", got)
	}
	noErr(t, "a review of the next wake", a.writes(t, aReview("A later one.")))
	a.wantKeptOfWake(t, orchestration.CauseEvent, orchestration.EventNewsTrigger)
	if got := a.lastReview(t); got.GetReview().GetNearestInvalidation() != "A later one." {
		t.Errorf("the latest review is %v", got)
	}
	// An install since is another agent, and reads nothing of it (D-307).
	a.agents.records[0].UID, a.token = "uid-two", "two"
	if _, err := a.core.GetWake(t.Context(), connect.NewRequest(&agentv1.GetWakeRequest{WakeId: a.wake})); connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Errorf("another install's read: %v", err)
	}
	if strings.Contains(a.log.String(), "secret") {
		t.Errorf("the log has a review's text:\n%s", a.log.String())
	}
}

// wantKeptOfWake checks what the latest review keeps of its wake, which the core took from the wake
// itself: its cause, when it began and the kinds of its events.
func (a *awakeAgent) wantKeptOfWake(t *testing.T, cause orchestration.Cause, kinds ...orchestration.EventKind) {
	t.Helper()
	got, err := a.wakes.Store.LatestReview(t.Context(), "fief-1", "uid-one")
	noErr(t, "the stored review", err)
	w, err := a.wakes.Store.Wake(t.Context(), got.Wake)
	noErr(t, "its wake", err)
	if got.WakeCause != cause || w.Started.IsZero() || !got.WakeBegan.Equal(w.Started) || !slices.Equal(got.WakeEvents, kinds) {
		t.Errorf("the review keeps a wake for %s of %v, told of %v; the wake began %v", got.WakeCause, got.WakeBegan, got.WakeEvents, w.Started)
	}
}

// wantReviewEntry checks the one entry of a review: the fief, the wake and the thesis version,
// and no word of it.
func (a *awakeAgent) wantReviewEntry(t *testing.T) {
	t.Helper()
	var found []string
	f := &outboxFixture{pool: a.pool}
	for _, j := range f.jobs(t) {
		if j.Action != string(identity.ActionReviewWritten) {
			continue
		}
		words := []string{j.ActorKind + "/" + j.ActorID, j.Outcome}
		for _, r := range j.Refs {
			words = append(words, r.Kind+"="+r.ID)
		}
		found = append(found, strings.Join(words, " "))
	}
	want := []string{"agent/agent-1 ok fief=fief-1 agent=agent-1 thesis=" + fiefThesis + " thesis_version=1 wake=1"}
	if !slices.Equal(found, want) {
		t.Errorf("the entries of reviews are %q, want %q", found, want)
	}
}

// TestAReviewIsRefused has reviews the core doesn't take: none of them is stored.
func TestAReviewIsRefused(t *testing.T) {
	t.Parallel()
	a := wakesAnAgent(t)
	long := aReview(strings.Repeat("secret", 100))
	err := a.writes(t, long)
	if connect.CodeOf(err) != connect.CodeInvalidArgument || !strings.Contains(err.Error(), "the nearest invalidation condition is longer than 500") ||
		strings.Contains(err.Error(), "secret") {
		t.Errorf("a review over a limit: %v, want it to say which part and quote nothing", err)
	}
	bad := aReview("A condition.")
	bad.LooksAgain = "soon"
	for name, r := range map[string]*agentv1.Review{"none": nil, "a day that is none": bad} {
		if err := a.writes(t, r); connect.CodeOf(err) != connect.CodeInvalidArgument {
			t.Errorf("%s: %v, want it invalid", name, err)
		}
	}
	a.token = "other"
	if err := a.writes(t, aReview("A condition.")); connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Errorf("another agent's review: %v", err)
	}
	a.token = "one"
	a.sleep()
	if err := a.writes(t, aReview("A condition.")); connect.CodeOf(err) != connect.CodeFailedPrecondition || refusalOf(err) != agentv1.CallRefusalReason_CALL_REFUSAL_REASON_WAKE_OVER {
		t.Errorf("a review after the wake: %v", err)
	}
	if n := one[int](t, &ledgerFixture{pool: a.pool}, "SELECT count(*) FROM orchestration.review"); n != 0 {
		t.Errorf("%d reviews are stored", n)
	}
}

// TestAnOrdersReasonIsOneStepAway has an intent keep the wake it was sent in, whose review says why,
// and the same intent sent again in a later wake keep the first one.
func TestAnOrdersReasonIsOneStepAway(t *testing.T) {
	t.Parallel()
	a := wakesAnAgent(t)
	buy := a.buys(t, "buy-1", demoBank(t))
	a.submits(t, buy)
	noErr(t, "writing the review", a.writes(t, aReview("A condition.")))
	first, err := a.wakes.Store.LatestReview(t.Context(), "fief-1", "uid-one")
	noErr(t, "the review", err)
	id, err := execution.NewIntentID("fief-1", "uid-one", "buy-1")
	noErr(t, "the intent's ID", err)
	sentIn := func() int64 {
		placed, err := executionpg.New(joined(a.pool)).Intent(t.Context(), id)
		noErr(t, "the intent", err)
		return placed.Wake
	}
	if got := sentIn(); got != int64(first.Wake) {
		t.Errorf("the intent was sent in wake %d, want %d", got, first.Wake)
	}
	a.wakesAgain(t)
	buy.WakeId = a.wake
	a.submits(t, buy)
	if got := sentIn(); got != int64(first.Wake) {
		t.Errorf("sent again, the intent is of wake %d, want %d", got, first.Wake)
	}
}

// proposing returns a review that proposes a new text of the thesis.
func proposing(statement string) *agentv1.Review {
	r := aReview("A condition.")
	r.ThesisProposal = &agentv1.ThesisProposal{
		Statement: statement, Horizon: agentv1.Horizon_HORIZON_SHORT_TERM, Instruments: []string{"AAA"},
		Invalidation: []string{"A secretfall."}, Sources: []string{"A secretfiling."}, Why: "A secretwhy.",
	}
	return r
}

// TestAnAgentProposesAThesis has the agent propose a text of its thesis in its review: it is
// kept and handed back to it, and the thesis stays as the owner wrote it (D-301).
func TestAnAgentProposesAThesis(t *testing.T) {
	t.Parallel()
	a := wakesAnAgent(t)
	if err := a.writes(t, proposing("Raise the lease.")); connect.CodeOf(err) != connect.CodeInvalidArgument || !strings.Contains(err.Error(), "names a lease size") {
		t.Errorf("a proposal with a lease size: %v", err)
	}
	if n := one[int](t, &ledgerFixture{pool: a.pool}, "SELECT count(*) FROM orchestration.review"); n != 0 {
		t.Fatalf("%d reviews are stored", n)
	}
	first := proposing("Demand secretly widens.")
	noErr(t, "writing the review", a.writes(t, first))
	noErr(t, "writing the same one again", a.writes(t, first))
	if err := a.writes(t, proposing("Another text.")); connect.CodeOf(err) != connect.CodeAlreadyExists {
		t.Errorf("another proposal for the wake: %v, want it to exist already", err)
	}
	got, err := a.core.GetThesis(t.Context(), connect.NewRequest(&agentv1.GetThesisRequest{WakeId: a.wake}))
	noErr(t, "reading the thesis", err)
	if th := got.Msg.GetThesis(); th.GetVersion() != 1 || strings.Contains(th.GetStatement(), "widens") {
		t.Errorf("the thesis is %v after a proposal", th)
	}
	if n := one[int](t, &ledgerFixture{pool: a.pool}, "SELECT count(*) FROM thesis.thesis"); n != 1 {
		t.Errorf("%d versions of the thesis after a proposal, want the owner's one", n)
	}
	a.wakesAgain(t)
	if last := a.lastReview(t); !proto.Equal(last.GetReview(), first) {
		t.Errorf("the next wake is told of %v", last)
	}
	a.ownerAccepts(t)
	if strings.Contains(a.log.String(), "secret") {
		t.Errorf("the log has a proposal's text:\n%s", a.log.String())
	}
}

// ownerAccepts has the owner accept what the agent's latest review proposes: the agent is told
// the new text in the wake it is in, and its fief stays as it was.
func (a *awakeAgent) ownerAccepts(t *testing.T) {
	t.Helper()
	last, err := a.wakes.Store.LatestReview(t.Context(), "fief-1", "uid-one")
	noErr(t, "the review", err)
	w, err := a.wakes.Store.Wake(t.Context(), last.Wake)
	noErr(t, "its wake", err)
	fief := func() *agentv1.Fief {
		got, failed := a.core.GetFief(t.Context(), connect.NewRequest(&agentv1.GetFiefRequest{WakeId: a.wake}))
		noErr(t, "reading the fief", failed)
		return got.Msg.GetFief()
	}
	before := fief()
	_, failed := ownersTheses(t, a.pool, &access{}).Accept(t.Context(), localUI, "owner", "fief-1", string(w.Name))
	noErr(t, "accepting", failed)
	got, err := a.core.GetThesis(t.Context(), connect.NewRequest(&agentv1.GetThesisRequest{WakeId: a.wake}))
	noErr(t, "reading the thesis", err)
	if th := got.Msg.GetThesis(); th.GetVersion() != 2 || th.GetStatement() != "Demand secretly widens." || th.GetHorizon() != agentv1.Horizon_HORIZON_SHORT_TERM {
		t.Errorf("the thesis the agent reads is %v", th)
	}
	if after := fief(); !proto.Equal(before, after) {
		t.Errorf("the fief was %v and is %v", before, after)
	}
}
