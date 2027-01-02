package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefspg "github.com/arkadiuss/openfief/internal/fiefs/postgres"
	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/orchestration"
	orchestrationapp "github.com/arkadiuss/openfief/internal/orchestration/app"
	orchestrationpg "github.com/arkadiuss/openfief/internal/orchestration/postgres"
	"github.com/arkadiuss/openfief/internal/thesis"
	thesisapp "github.com/arkadiuss/openfief/internal/thesis/app"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
)

// theOwner admits the session token "owner" only.
type theOwner struct{}

func (theOwner) OwnerSession(_ context.Context, _, token string) (string, error) {
	if token != "owner" {
		return "", thesisapp.ErrNotOwner
	}
	return "aaaaaaaaaaaaaaaa", nil
}

// ownersTheses are the draft theses over pool as the core wires them, but for the check of
// the owner's session, which TestDraftThesesAreTheOwnersAlone pins.
func ownersTheses(t *testing.T, pool *pgxpool.Pool, acc *access) *thesisapp.Theses {
	t.Helper()
	out, err := newOutbox(pool, time.Now)
	noErr(t, "the outbox", err)
	return thesisapp.New(thesispg.New(joined(pool)), theOwner{}, acc.tellingEdits(thesisAudit{out: out}, out.insert), newCallID, time.Now,
		proposedTheses{store: orchestrationpg.New(joined(pool))}, fiefsThesis{store: fiefspg.New(joined(pool))})
}

// proposalsFixture is two leased fiefs, f1 and f2, on one thesis at its first version.
type proposalsFixture struct {
	*placedFixture

	wakes  *orchestrationpg.Store
	theses *thesisapp.Theses
}

func newProposalsFixture(t *testing.T) *proposalsFixture {
	t.Helper()
	f := &proposalsFixture{placedFixture: newPlacedFixture(t)}
	noErr(t, "saving the thesis", f.saves(t, 0, nil))
	f.at = f.at.Add(time.Hour)
	f.proposeOnAccount(t)
	f.proposeOf(t, "f2", "agent-1", "sleeve-1")
	for _, id := range []fiefs.ID{"f1", "f2"} {
		noErr(t, "approving", f.fiefs.Approve(t.Context(), id, terms(fiefs.ModeApproveEach)))
	}
	f.wakes = orchestrationpg.New(joined(f.pool))
	for _, id := range []fiefs.ID{"f1", "f2"} {
		_, err := f.wakes.Follow(t.Context(), id)
		noErr(t, "following the fief", err)
	}
	f.theses = ownersTheses(t, f.pool, &access{authorization: f.az, fiefs: f.access})
	f.work(t)
	return f
}

// wake records a wake of the fief's agent, with a review when holds says so, and a proposed
// text under the version base when statement isn't empty.
func (f *proposalsFixture) wake(t *testing.T, fief fiefs.ID, reviewed bool, base int, statement string) orchestrationapp.Wake {
	t.Helper()
	ctx := t.Context()
	id, err := f.wakes.Record(ctx, &orchestrationapp.Wake{
		Fief: fief, Agent: "agent-1", Cause: orchestration.CauseActivation, Recorded: f.at, Overdue: f.at.Add(time.Hour), Try: 1, For: f.at,
	}, []orchestrationapp.EventID{})
	noErr(t, "recording a wake", err)
	w, err := f.wakes.Wake(ctx, id)
	noErr(t, "reading the wake", err)
	if reviewed {
		review := orchestration.Review{Holds: orchestration.ThesisHoldsYes, Nearest: "None."}
		if statement != "" {
			review.Proposal = &orchestration.ThesisProposal{Why: "A why.", Draft: *draftSaying(t, statement)}
		}
		noErr(t, "a review", f.wakes.AddReview(ctx, &orchestrationapp.WrittenReview{
			Wake: id, Fief: fief, Agent: "agent-1", Install: "uid-one", ThesisVersion: base, Written: f.at,
			WakeCause: orchestration.CauseActivation, WakeBegan: f.at, Review: review,
		}))
	}
	noErr(t, "ending the wake", endUnstarted(ctx, f.wakes, id, f.at))
	return w
}

func (f *proposalsFixture) accept(ctx context.Context, fief fiefs.ID, wake string) (thesis.Thesis, error) {
	return f.theses.Accept(ctx, localUI, "owner", string(fief), wake) //nolint:wrapcheck // the test reads the use case's own error
}

// wantVersions checks how many versions the thesis has, and what the latest says.
func (f *proposalsFixture) wantVersions(t *testing.T, step string, versions int, latest string) {
	t.Helper()
	got, err := thesispg.New(joined(f.pool)).Get(t.Context(), fiefThesis)
	noErr(t, "reading the thesis", err)
	if len(got.Versions) != versions || got.Latest().Draft.Statement != latest {
		t.Errorf("%s: %d versions, the latest says %q; want %d and %q", step, len(got.Versions), got.Latest().Draft.Statement, versions, latest)
	}
}

// editEntries are the audit entries of edits of theses, each as its actor and what it names.
func editEntries(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	var out []string
	for _, j := range (&outboxFixture{pool: pool}).jobs(t) {
		if j.Action != string(identity.ActionThesisEdited) {
			continue
		}
		words := []string{j.ActorKind + "/" + j.ActorID, j.Outcome}
		for _, r := range j.Refs {
			words = append(words, r.Kind+"="+r.ID)
		}
		out = append(out, strings.Join(words, " "))
	}
	return out
}

// fiefsAsStored is every row of the fiefs: their leases, modes, rules and what they may trade.
func fiefsAsStored(t *testing.T, pool *pgxpool.Pool) map[string]string {
	t.Helper()
	rows, err := pool.Query(t.Context(), "SELECT tablename FROM pg_tables WHERE schemaname = 'fiefs'")
	noErr(t, "the tables", err)
	tables, err := pgx.CollectRows(rows, pgx.RowTo[string])
	noErr(t, "the tables", err)
	out := map[string]string{}
	for _, name := range tables {
		var all string
		noErr(t, "reading "+name, pool.QueryRow(t.Context(), "SELECT coalesce(string_agg(t::text, ';' ORDER BY t::text), '') FROM fiefs."+pgx.Identifier{name}.Sanitize()+" t").Scan(&all))
		out[name] = all
	}
	return out
}

// TestAcceptingWhatIsNotProposed refuses a wake that proposes nothing for the fief, and a
// session that isn't the owner's.
func TestAcceptingWhatIsNotProposed(t *testing.T) {
	t.Parallel()
	f := newProposalsFixture(t)
	ctx := t.Context()
	silent := string(f.wake(t, "f1", false, 0, "").Name)
	plain := string(f.wake(t, "f1", true, 1, "").Name)
	proposing := string(f.wake(t, "f1", true, 1, "Demand widens.").Name)
	for name, of := range map[string]struct {
		fief fiefs.ID
		wake string
	}{
		"a wake without a review": {"f1", silent}, "a review without a proposal": {"f1", plain},
		"a wake of another fief": {"f2", proposing}, "no such wake": {"f1", "none"}, "no such fief": {"none", proposing},
	} {
		if _, err := f.accept(ctx, of.fief, of.wake); !errors.Is(err, thesisapp.ErrNoProposal) {
			t.Errorf("%s: %v, want no proposal", name, err)
		}
	}
	if _, err := f.theses.Accept(ctx, localUI, "viewer", "f1", proposing); !errors.Is(err, thesisapp.ErrNotOwner) {
		t.Errorf("a session that isn't the owner's: %v", err)
	}
	f.wantVersions(t, "refused", 1, firstText)
}

// firstText is what the fixture's thesis says at version 1.
const firstText = "Demand lasts, as version 1 says."

// TestAcceptingAProposedThesis has the owner accept what a fief's agent proposed (D-301): it
// becomes the next version of the thesis once, for both fiefs on it, with an entry that names
// the fief and the wake and no text, and nothing of a fief changes.
func TestAcceptingAProposedThesis(t *testing.T) {
	t.Parallel()
	f := newProposalsFixture(t)
	ctx := t.Context()
	made := f.wake(t, "f1", true, 1, "Demand widens.")
	proposing, number := string(made.Name), int64(made.ID)
	other := string(f.wake(t, "f2", true, 1, "Demand falls.").Name)

	before := fiefsAsStored(t, f.pool)
	for range 2 {
		got, err := f.accept(ctx, "f1", proposing)
		noErr(t, "accepting", err)
		if got.ID != fiefThesis || got.Latest().Number != 2 {
			t.Errorf("Accept = %+v, want version 2", got)
		}
	}
	f.wantVersions(t, "accepted twice", 2, "Demand widens.")
	if diff := cmp.Diff(before, fiefsAsStored(t, f.pool)); diff != "" {
		t.Errorf("accepting changed the fiefs (-before +after):\n%s", diff)
	}
	f.wantFollowed(t, []int{1, 2})
	accepted := "owner/aaaaaaaaaaaaaaaa ok thesis=" + fiefThesis + " thesis_version=2 fief=f1 wake=" + strconv.FormatInt(number, 10)
	if diff := cmp.Diff([]string{accepted}, editEntries(t, f.pool)); diff != "" {
		t.Errorf("the entries (-want +got):\n%s", diff)
	}

	// What was written under the first version no longer applies, and an edit by hand is
	// entered as it was.
	if _, err := f.accept(ctx, "f2", other); !errors.Is(err, thesis.ErrStale) {
		t.Errorf("a proposal under an old version: %v, want ErrStale", err)
	}
	f.wantVersions(t, "stale", 2, "Demand widens.")
	_, err := f.theses.Edit(ctx, localUI, "owner", fiefThesis, 2, draftSaying(t, "The owner's own."))
	noErr(t, "editing", err)
	got, err := f.accept(ctx, "f1", proposing)
	noErr(t, "accepting an accepted wake after an edit", err)
	if got.Latest().Number != 3 {
		t.Errorf("Accept = version %d, want the thesis as it is, at 3", got.Latest().Number)
	}
	byHand := "owner/aaaaaaaaaaaaaaaa ok thesis=" + fiefThesis + " thesis_version=3"
	if diff := cmp.Diff([]string{accepted, byHand}, editEntries(t, f.pool)); diff != "" {
		t.Errorf("the entries (-want +got):\n%s", diff)
	}
}

// wantFollowed checks that both fiefs are to be placed in SpiceDB, and follow the versions.
func (f *proposalsFixture) wantFollowed(t *testing.T, versions []int) {
	t.Helper()
	if placed := f.work(t); !slices.Equal(placed, []string{"f1", "f2"}) {
		t.Errorf("the fiefs placed in SpiceDB are %v, want f1 and f2", placed)
	}
	for _, id := range []fiefs.ID{"f1", "f2"} {
		got, err := f.access.ThesisVersions(t.Context(), id)
		noErr(t, "the versions it follows", err)
		if !slices.Equal(got, versions) {
			t.Errorf("%s follows %v, want %v", id, got, versions)
		}
	}
}

// TestAcceptingAtOnce holds the thesis while two calls accept, so that they overlap for
// certain: of one wake both succeed with one version, and of two wakes under one version one
// is stale.
func TestAcceptingAtOnce(t *testing.T) {
	t.Parallel()
	for name, of := range map[string]struct {
		second fiefs.ID
		stale  int
	}{"one wake twice": {second: "f1"}, "two wakes": {second: "f2", stale: 1}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newProposalsFixture(t)
			one := string(f.wake(t, "f1", true, 1, "Demand widens.").Name)
			two := one
			if of.second != "f1" {
				two = string(f.wake(t, of.second, true, 1, "Demand widens.").Name)
			}
			var firstErr, secondErr error
			f.overlapOnTheThesis(t,
				func() { _, firstErr = f.accept(t.Context(), "f1", one) },
				func() { _, secondErr = f.accept(t.Context(), of.second, two) })
			wantStale(t, of.stale, firstErr, secondErr)
			f.wantVersions(t, name, 2, "Demand widens.")
			if got := editEntries(t, f.pool); len(got) != 1 {
				t.Errorf("the entries are %q, want one", got)
			}
		})
	}
}

// wantStale checks that so many of the calls were stale, and that the others succeeded.
func wantStale(t *testing.T, want int, calls ...error) {
	t.Helper()
	stale := 0
	for _, err := range calls {
		if errors.Is(err, thesis.ErrStale) {
			stale++
		} else if err != nil {
			t.Errorf("accepting: %v", err)
		}
	}
	if stale != want {
		t.Errorf("%d calls were stale, want %d: %v", stale, want, calls)
	}
}

// overlapOnTheThesis holds the thesis, starts first and, once it waits for a lock, second,
// and lets the thesis go when second waits too.
func (f *proposalsFixture) overlapOnTheThesis(t *testing.T, first, second func()) {
	t.Helper()
	held, err := f.pool.BeginTx(t.Context(), pgx.TxOptions{})
	noErr(t, "beginning", err)
	var wg sync.WaitGroup
	// The thesis is let go before the two are waited for, also when the test fails here.
	defer wg.Wait()
	defer func() {
		if left := held.Rollback(context.WithoutCancel(t.Context())); left != nil && !errors.Is(left, pgx.ErrTxClosed) {
			t.Errorf("letting the thesis go: %v", left)
		}
	}()
	_, err = held.Exec(t.Context(), "SELECT FROM thesis.thesis WHERE thesis_id = $1 AND version = 1 FOR UPDATE", fiefThesis)
	noErr(t, "holding the thesis", err)
	const waiting = "SELECT count(*) >= %d FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'"
	wg.Go(first)
	f.until(t, fmt.Sprintf(waiting, 1))
	wg.Go(second)
	f.until(t, fmt.Sprintf(waiting, 2))
	noErr(t, "letting the thesis go", held.Rollback(t.Context()))
}
