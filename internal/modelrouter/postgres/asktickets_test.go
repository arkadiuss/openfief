package postgres_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/arkadiuss/openfief/internal/modelrouter"
	"github.com/arkadiuss/openfief/internal/modelrouter/postgres"
)

// ticketID is a synthetic ticket ID: 64 hex digits.
func ticketID(c string) string { return strings.Repeat(c, 64) }

// issuedAt is when the tests' tickets are issued.
func issuedAt() time.Time { return time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC) }

// takeOne counts one call of 100 tokens that offers tools against the ticket
// under ticketID("a") through store, and returns the ticket as counted.
func takeOne(t *testing.T, store *postgres.Store) (modelrouter.AskTicket, error) {
	t.Helper()
	var seen modelrouter.AskTicket
	err := store.UpdateAskTicket(t.Context(), ticketID("a"), func(tk modelrouter.AskTicket) (modelrouter.AskTicket, error) {
		if _, err := tk.Take(issuedAt().Add(time.Second), "session-a", true, 100); err != nil {
			return tk, fmt.Errorf("taking a call: %w", err)
		}
		seen = tk
		return tk, nil
	})
	if err != nil {
		return seen, fmt.Errorf("updating: %w", err)
	}
	return seen, nil
}

func TestAskTicketsCountEveryCallAndSurviveANewStore(t *testing.T) {
	t.Parallel()
	pool := newPool(t)
	tk := modelrouter.NewAskTicket("session-a", true, issuedAt(), modelrouter.DefaultAskCaps())
	if err := postgres.New(pool).IssueAskTicket(t.Context(), ticketID("a"), &tk); err != nil {
		t.Fatalf("IssueAskTicket: %v", err)
	}
	if _, err := takeOne(t, postgres.New(pool)); err != nil {
		t.Fatalf("first call: %v", err)
	}
	got, err := takeOne(t, postgres.New(pool))
	if err != nil {
		t.Fatalf("second call through another store: %v", err)
	}
	want := tk
	want.ModelCalls, want.ToolRounds, want.OutputTokens, want.Caps.Lifetime = 2, 2, 200, 0
	if diff := cmp.Diff(want, got, cmpopts.EquateApproxTime(time.Microsecond), cmpopts.EquateEmpty()); diff != "" {
		t.Errorf("ticket after two calls through two stores (-want +got):\n%s", diff)
	}
}

func TestAskTicketsAFailingChangeStoresNothing(t *testing.T) {
	t.Parallel()
	pool := newPool(t)
	tk := modelrouter.NewAskTicket("session-a", false, issuedAt(), modelrouter.DefaultAskCaps())
	if err := postgres.New(pool).IssueAskTicket(t.Context(), ticketID("a"), &tk); err != nil {
		t.Fatal(err)
	}
	err := postgres.New(pool).UpdateAskTicket(t.Context(), ticketID("a"), func(tk modelrouter.AskTicket) (modelrouter.AskTicket, error) {
		tk.ModelCalls = 99
		return tk, modelrouter.ErrAskQuestionSpent
	})
	if !errors.Is(err, modelrouter.ErrAskQuestionSpent) {
		t.Errorf("a failing change = %v, want its error", err)
	}
	if got, err := takeOne(t, postgres.New(pool)); err != nil || got.ModelCalls != 1 {
		t.Errorf("after a failed change the next call made the ticket %d calls (%v), want 1", got.ModelCalls, err)
	}
}

func TestAskTicketsUnknownOrExpiredAreGone(t *testing.T) {
	t.Parallel()
	pool := newPool(t)
	store := postgres.New(pool)
	ctx := t.Context()
	noop := func(t modelrouter.AskTicket) (modelrouter.AskTicket, error) { return t, nil }
	if err := store.UpdateAskTicket(ctx, ticketID("b"), noop); !errors.Is(err, modelrouter.ErrNoAskTicket) {
		t.Errorf("an unknown ticket = %v, want ErrNoAskTicket", err)
	}
	issued := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	old := modelrouter.NewAskTicket("s", false, issued, modelrouter.DefaultAskCaps())
	if err := store.IssueAskTicket(ctx, ticketID("c"), &old); err != nil {
		t.Fatal(err)
	}
	later := modelrouter.NewAskTicket("s", false, issued.Add(time.Hour), modelrouter.DefaultAskCaps())
	if err := store.IssueAskTicket(ctx, ticketID("d"), &later); err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateAskTicket(ctx, ticketID("c"), noop); !errors.Is(err, modelrouter.ErrNoAskTicket) {
		t.Errorf("a ticket that expired before a newer one was issued = %v, want it forgotten", err)
	}
	if err := store.UpdateAskTicket(ctx, ticketID("d"), noop); err != nil {
		t.Errorf("the newer ticket: %v", err)
	}
}

// TestAskTicketsTwoCallsAtOnceCantBothTakeTheLastPlace checks that the row
// lock holds a ticket's cap of model calls against calls at once.
func TestAskTicketsTwoCallsAtOnceCantBothTakeTheLastPlace(t *testing.T) {
	t.Parallel()
	pool := newPool(t)
	store := postgres.New(pool)
	ctx := t.Context()
	issued := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	tk := modelrouter.NewAskTicket("s", false, issued, modelrouter.DefaultAskCaps())
	if err := store.IssueAskTicket(ctx, ticketID("e"), &tk); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	passed := 0
	for range 20 {
		wg.Go(func() {
			err := store.UpdateAskTicket(ctx, ticketID("e"), func(t modelrouter.AskTicket) (modelrouter.AskTicket, error) {
				if _, err := t.Take(issued, "s", false, 1); err != nil {
					return t, fmt.Errorf("taking a call: %w", err)
				}
				return t, nil
			})
			if err == nil {
				mu.Lock()
				passed++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if passed != 7 {
		t.Errorf("%d of 20 calls at once passed, want exactly the 7 a question may make", passed)
	}
}

func TestAskTicketsKeepTheCallsHandedOut(t *testing.T) {
	t.Parallel()
	pool := newPool(t)
	tk := modelrouter.NewAskTicket("session-a", false, issuedAt(), modelrouter.DefaultAskCaps())
	if err := postgres.New(pool).IssueAskTicket(t.Context(), ticketID("f"), &tk); err != nil {
		t.Fatal(err)
	}
	settle := func(tk modelrouter.AskTicket) (modelrouter.AskTicket, error) {
		call, err := tk.Take(issuedAt(), "session-a", true, 10)
		if err != nil {
			return tk, fmt.Errorf("taking a call: %w", err)
		}
		if err := tk.Settle(call, []modelrouter.Tool{{Name: "show"}}, []modelrouter.ToolCall{{ID: "a", Name: "show"}, {ID: "b", Name: "quote"}}, 3); err != nil {
			return tk, fmt.Errorf("settling a call: %w", err)
		}
		return tk, nil
	}
	if err := postgres.New(pool).UpdateAskTicket(t.Context(), ticketID("f"), settle); err != nil {
		t.Fatal(err)
	}
	var got map[string]string
	err := postgres.New(pool).UpdateAskTicket(t.Context(), ticketID("f"), func(tk modelrouter.AskTicket) (modelrouter.AskTicket, error) {
		got = tk.HandedCalls
		return tk, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(map[string]string{"a": "show", "b": ""}, got); diff != "" {
		t.Errorf("calls handed out, read back (-want +got):\n%s", diff)
	}
}

// TestAskTicketsAReusedToolCallIDKeepsNothing checks that the database's
// tickets behave as the process's: an answer that reuses the ID of a call an
// earlier answer handed out is counted, and the handed_calls column still
// names the earlier call's tool.
func TestAskTicketsAReusedToolCallIDKeepsNothing(t *testing.T) {
	t.Parallel()
	pool := newPool(t)
	tk := modelrouter.NewAskTicket("session-a", false, issuedAt(), modelrouter.DefaultAskCaps())
	if err := postgres.New(pool).IssueAskTicket(t.Context(), ticketID("9"), &tk); err != nil {
		t.Fatal(err)
	}
	if err := answerWith(t, postgres.New(pool), modelrouter.ToolCall{ID: "q", Name: "quote"}); err != nil {
		t.Fatalf("the first answer: %v", err)
	}
	err := answerWith(t, postgres.New(pool), modelrouter.ToolCall{ID: "c", Name: "calc"}, modelrouter.ToolCall{ID: "q", Name: "calc"})
	if !errors.Is(err, modelrouter.ErrAskToolCallID) {
		t.Errorf("an answer that reuses an ID = %v, want ErrAskToolCallID", err)
	}
	var got modelrouter.AskTicket
	err = postgres.New(pool).UpdateAskTicket(t.Context(), ticketID("9"), func(tk modelrouter.AskTicket) (modelrouter.AskTicket, error) {
		got = tk
		return tk, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(map[string]string{"q": "quote"}, got.HandedCalls); diff != "" {
		t.Errorf("calls handed out, read back (-want +got):\n%s", diff)
	}
	if got.ModelCalls != 2 || got.ToolCalls != 3 || got.OutputTokens != 6 {
		t.Errorf("counted %d calls, %d tool calls and %d tokens, want 2, 3 and 6: the refused answer stays counted", got.ModelCalls, got.ToolCalls, got.OutputTokens)
	}
}

// answerWith counts one call of 10 tokens offering quote and calc against the
// ticket under ticketID("9") through store, whose answer asked for calls and
// used 3 tokens, and returns what Settle said of it; the ticket is stored
// either way.
func answerWith(t *testing.T, store *postgres.Store, calls ...modelrouter.ToolCall) error {
	t.Helper()
	var settled error
	err := store.UpdateAskTicket(t.Context(), ticketID("9"), func(tk modelrouter.AskTicket) (modelrouter.AskTicket, error) {
		call, err := tk.Take(issuedAt(), "session-a", true, 10)
		if err != nil {
			return tk, fmt.Errorf("taking a call: %w", err)
		}
		settled = tk.Settle(call, []modelrouter.Tool{{Name: "quote"}, {Name: "calc"}}, calls, 3)
		return tk, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if settled != nil {
		return fmt.Errorf("settling the answer: %w", settled)
	}
	return nil
}

// TestAskTicketsTheSweepForgetsOnlyExpiredTickets checks the sweep the core
// runs on its own schedule: a ticket that has expired by the sweep's time,
// one expiring exactly then included, is deleted with the tool-call IDs it
// holds, and one still valid stays, whether or not another question is
// admitted.
func TestAskTicketsTheSweepForgetsOnlyExpiredTickets(t *testing.T) {
	t.Parallel()
	caps := modelrouter.DefaultAskCaps()
	sweptAt := issuedAt().Add(caps.Lifetime)
	tests := []struct {
		name   string
		issued time.Time
		gone   bool
	}{
		{name: "expired a minute before the sweep", issued: issuedAt().Add(-time.Minute), gone: true},
		{name: "expiring as the sweep runs", issued: issuedAt(), gone: true},
		{name: "valid a second longer", issued: issuedAt().Add(time.Second)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			store := postgres.New(newPool(t))
			tk := modelrouter.NewAskTicket("s", false, tt.issued, caps)
			tk.HandedCalls = map[string]string{"call-1": "show"}
			if err := store.IssueAskTicket(t.Context(), ticketID("f"), &tk); err != nil {
				t.Fatal(err)
			}
			n, err := store.ForgetExpiredAskTickets(t.Context(), sweptAt)
			if err != nil {
				t.Fatalf("ForgetExpiredAskTickets: %v", err)
			}
			want := int64(0)
			if tt.gone {
				want = 1
			}
			noop := func(t modelrouter.AskTicket) (modelrouter.AskTicket, error) { return t, nil }
			updateErr := store.UpdateAskTicket(t.Context(), ticketID("f"), noop)
			if n != want || errors.Is(updateErr, modelrouter.ErrNoAskTicket) != tt.gone {
				t.Errorf("the sweep deleted %d and the ticket then reads %v; want %d deleted and gone %v", n, updateErr, want, tt.gone)
			}
		})
	}
}

// TestAskTicketsKeepTheConversationTheyServe checks that the database keeps
// the conversation a ticket is bound to, as the process's tickets do: a call
// through another store must still continue it, and one that doesn't is
// refused with the ticket left as it was.
func TestAskTicketsKeepTheConversationTheyServe(t *testing.T) {
	t.Parallel()
	pool := newPool(t)
	tk := modelrouter.NewAskTicket("session-a", false, issuedAt(), modelrouter.DefaultAskCaps())
	if err := postgres.New(pool).IssueAskTicket(t.Context(), ticketID("c"), &tk); err != nil {
		t.Fatal(err)
	}
	question := []modelrouter.Message{
		{Role: modelrouter.MessageSystem, Content: "the box's instructions"},
		{Role: modelrouter.MessageUser, Content: "SECRET-QUESTION-TEXT"},
	}
	continueWith := func(msgs []modelrouter.Message) error {
		return postgres.New(pool).UpdateAskTicket(t.Context(), ticketID("c"), func(tk modelrouter.AskTicket) (modelrouter.AskTicket, error) {
			if err := tk.Continue(msgs); err != nil {
				return tk, fmt.Errorf("continuing: %w", err)
			}
			return tk, nil
		})
	}
	tests := []struct {
		name string
		msgs []modelrouter.Message
		want error
	}{
		{name: "the first call binds it", msgs: question},
		{name: "another question is refused", msgs: []modelrouter.Message{question[0], {Role: modelrouter.MessageUser, Content: "SECRET-OTHER-QUESTION"}}, want: modelrouter.ErrAskOtherConversation},
		{name: "the next round continues it", msgs: append(slices.Clone(question), modelrouter.Message{Role: modelrouter.MessageAssistant, Content: "SECRET-ANSWER"})},
		{name: "the first call's messages alone no longer do", msgs: question, want: modelrouter.ErrAskOtherConversation},
	}
	for _, tt := range tests { // in order: each step reads the one before
		err := continueWith(tt.msgs)
		if (tt.want == nil) != (err == nil) || (tt.want != nil && !errors.Is(err, tt.want)) {
			t.Errorf("%s: UpdateAskTicket = %v, want %v", tt.name, err, tt.want)
		}
	}
}
