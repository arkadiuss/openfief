package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/arkadiuss/openfief/plugins/agent-scripted/script"
	agentv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/agent/v1"
	"github.com/arkadiuss/openfief/sdk/go/openfief"
	"github.com/arkadiuss/openfief/sdk/go/openfief/agenttest"
)

var errLost = errors.New("the answer got lost")

func instrument(n int) *agentv1.Instrument {
	return &agentv1.Instrument{Isin: fmt.Sprintf("XX%010d", n), Symbol: fmt.Sprintf("SYN%d", n)}
}

func pln(amount string) *agentv1.Money { return &agentv1.Money{Amount: amount, Currency: "PLN"} }

// due is when the wakes of the tests are due.
func due() time.Time { return time.Date(2026, 3, 2, 17, 0, 0, 0, time.UTC) }

// setup is a fief of 5,000 PLN that may buy instrument 1, which fell to 90 today after
// weeks at 100, and holds instrument 3, which it may no longer buy and which rose.
func setup() agenttest.Setup {
	prices := func(last string) []*agentv1.DailyPrice {
		out := make([]*agentv1.DailyPrice, 0, 30)
		for i := range 30 {
			out = append(out, &agentv1.DailyPrice{Date: due().AddDate(0, 0, i-29).Format(time.DateOnly), Close: pln("100")})
		}
		out[29].Close = pln(last)
		return out
	}
	return agenttest.Setup{
		Fief: &agentv1.Fief{
			Mode: agentv1.FiefMode_FIEF_MODE_AUTOTRADE, Lease: pln("5000"), Available: pln("4000"),
			Instruments: []*agentv1.Instrument{instrument(1)},
			Holdings:    []*agentv1.Holding{{Instrument: instrument(3), Quantity: "9", AvailableQuantity: "9", Cost: pln("900")}},
			Limits: &agentv1.FiefLimits{
				Sides:  []agentv1.Side{agentv1.Side_SIDE_BUY, agentv1.Side_SIDE_SELL},
				MaxBuy: pln("1000"), ExpiresAt: timestamppb.New(due().AddDate(1, 0, 0)), PriceBandPercent: "5",
				RateLimit: &agentv1.RateLimit{MaxIntents: 60},
			},
		},
		Thesis: &agentv1.Thesis{Version: 3},
		Prices: map[string][]*agentv1.DailyPrice{instrument(1).GetIsin(): prices("90"), instrument(3).GetIsin(): prices("110")},
	}
}

func scripted(name script.Name) *agent {
	return &agent{cfg: &script.Config{Script: name}, log: slog.New(slog.DiscardHandler), retryAfter: time.Millisecond}
}

func scheduled() *agentv1.Wake {
	return &agentv1.Wake{Cause: agentv1.WakeCause_WAKE_CAUSE_SCHEDULE, DueAt: timestamppb.New(due())}
}

// TestEveryScriptSendsWhatTheContractAllows wakes each script once through the server a
// pod runs: Core takes all it sends.
func TestEveryScriptSendsWhatTheContractAllows(t *testing.T) {
	t.Parallel()
	want := map[script.Name]int{script.Trade: 2, script.Burst: 50, script.Refusals: 3, script.Resting: 1}
	for _, name := range script.Names() {
		t.Run(string(name), func(t *testing.T) {
			t.Parallel()
			core := agenttest.NewCore(t, setup(), scripted(name).wake)
			if err := core.Run(t.Context(), scheduled()); err != nil {
				t.Fatalf("Run: %v", err)
			}
			if sent, taken := len(core.Sent()), len(core.Intents()); sent != want[name] || taken != sent {
				t.Errorf("it sent %d intents, of which %d were taken; want %d", sent, taken, want[name])
			}
			for _, i := range core.Sent() {
				if i.GetThesisVersion() != 3 {
					t.Errorf("%s names version %d of the thesis, want 3", i.GetIntentId(), i.GetThesisVersion())
				}
			}
		})
	}
}

// TestASecondWakeOfTheDayTradesNothingMore checks that Trade's IDs are of the day: the
// core has them already, also once the intents are filled.
func TestASecondWakeOfTheDayTradesNothingMore(t *testing.T) {
	t.Parallel()
	core := agenttest.NewCore(t, setup(), scripted(script.Trade).wake)
	for range 2 {
		if err := core.Run(t.Context(), scheduled()); err != nil {
			t.Fatalf("Run: %v", err)
		}
		for _, i := range core.Intents() {
			i.Status = agentv1.IntentStatus_INTENT_STATUS_ENDED
			core.SetIntent(i)
		}
	}
	if sent, taken := len(core.Sent()), len(core.Intents()); sent != 4 || taken != 2 {
		t.Errorf("it sent %d intents, of which %d were taken; want 4 and 2", sent, taken)
	}
}

// TestRefusalsKnowsWhetherTheScopeHasEnded checks that the buy an ended scope denies is
// sent only when the scope has surely ended, which a wake that is due by a schedule shows.
func TestRefusalsKnowsWhetherTheScopeHasEnded(t *testing.T) {
	t.Parallel()
	end := time.Now().Add(time.Hour)
	tests := map[string]struct {
		wake *agentv1.Wake
		want int
	}{
		"due at the scope's end":               {&agentv1.Wake{Cause: agentv1.WakeCause_WAKE_CAUSE_SCHEDULE, DueAt: timestamppb.New(end)}, 1},
		"on activation, ending with the scope": {&agentv1.Wake{Cause: agentv1.WakeCause_WAKE_CAUSE_ACTIVATION, EndsAt: timestamppb.New(end)}, 0},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := setup()
			s.Fief.Limits.ExpiresAt = timestamppb.New(end)
			s.Prices[instrument(1).GetIsin()] = []*agentv1.DailyPrice{{Date: end.UTC().Format(time.DateOnly), Close: pln("90")}}
			core := agenttest.NewCore(t, s, scripted(script.Refusals).wake)
			if err := core.Run(t.Context(), tt.wake); err != nil {
				t.Fatalf("Run: %v", err)
			}
			if got := len(core.Sent()); got != tt.want {
				t.Errorf("it sent %d intents, want %d", got, tt.want)
			}
		})
	}
}

// TestEventsWakeOnlyTrade checks that the scripts of the criteria don't answer their own
// denials and fills with more intents.
func TestEventsWakeOnlyTrade(t *testing.T) {
	t.Parallel()
	for _, name := range script.Names() {
		t.Run(string(name), func(t *testing.T) {
			t.Parallel()
			core := agenttest.NewCore(t, setup(), scripted(name).wake)
			w := scheduled()
			w.Cause = agentv1.WakeCause_WAKE_CAUSE_EVENTS
			if err := core.Run(t.Context(), w); err != nil {
				t.Fatalf("Run: %v", err)
			}
			if got := len(core.Sent()) > 0; got != (name == script.Trade) {
				t.Errorf("it sent %d intents", len(core.Sent()))
			}
		})
	}
}

// TestItEndsTheWakeWhenNothingWillBeTaken checks the refusals after which another
// intent would only be refused again, and those after which it goes on.
func TestItEndsTheWakeWhenNothingWillBeTaken(t *testing.T) {
	t.Parallel()
	const all = 3
	tests := map[agentv1.IntentRefusal]struct {
		sent int
		ok   bool
	}{
		agentv1.IntentRefusal_INTENT_REFUSAL_KILLED:       {1, true},
		agentv1.IntentRefusal_INTENT_REFUSAL_NOT_ACTIVE:   {1, true},
		agentv1.IntentRefusal_INTENT_REFUSAL_DRAFT_ONLY:   {1, true},
		agentv1.IntentRefusal_INTENT_REFUSAL_RATE_LIMITED: {1, true},
		agentv1.IntentRefusal_INTENT_REFUSAL_ID_TAKEN:     {all, true},
		agentv1.IntentRefusal_INTENT_REFUSAL_UNAVAILABLE:  {all, true},
		agentv1.IntentRefusal_INTENT_REFUSAL_INVALID:      {all, false},
		agentv1.IntentRefusal_INTENT_REFUSAL_FAILED:       {all, false},
	}
	for refusal, tt := range tests {
		t.Run(refusal.String(), func(t *testing.T) {
			t.Parallel()
			s := setup()
			s.Verdict = func(*agentv1.SubmitIntentRequest) *agentv1.SubmitIntentResponse {
				return &agentv1.SubmitIntentResponse{Result: &agentv1.SubmitIntentResponse_Refusal{Refusal: refusal}}
			}
			core := agenttest.NewCore(t, s, scripted(script.Refusals).wake)
			if err := core.Run(t.Context(), scheduled()); (err == nil) != tt.ok {
				t.Errorf("Run = %v, want it done: %t", err, tt.ok)
			}
			if got := len(core.Sent()); got != tt.sent {
				t.Errorf("it sent %d intents, want %d", got, tt.sent)
			}
		})
	}
}

// TestARefusedCallEndsTheWake checks that only a wake whose time was up counts as
// failed, and that no refused call is made again.
func TestARefusedCallEndsTheWake(t *testing.T) {
	t.Parallel()
	for reason, ok := range map[agentv1.CallRefusalReason]bool{
		agentv1.CallRefusalReason_CALL_REFUSAL_REASON_KILLED:          true,
		agentv1.CallRefusalReason_CALL_REFUSAL_REASON_AGENTS_OFF:      true,
		agentv1.CallRefusalReason_CALL_REFUSAL_REASON_FIEF_NOT_ACTIVE: true,
		agentv1.CallRefusalReason_CALL_REFUSAL_REASON_WAKE_OVER:       false,
	} {
		for _, name := range []script.Name{script.Burst, script.Refusals} {
			t.Run(reason.String()+"/"+string(name), func(t *testing.T) {
				t.Parallel()
				var core *agenttest.Core
				var once sync.Once
				a := scripted(name)
				a.log = slog.New(slog.NewTextHandler(writer(func() { once.Do(func() { core.Refuse(reason) }) }), nil))
				core = agenttest.NewCore(t, setup(), a.wake)
				if err := core.Run(t.Context(), scheduled()); (err == nil) != ok {
					t.Errorf("Run = %v, want it done: %t", err, ok)
				}
				if len(core.Sent()) != 0 {
					t.Errorf("%d intents arrived", len(core.Sent()))
				}
			})
		}
	}
}

// writer calls itself for each line of a log: the agent logs once it has decided and
// before it sends.
type writer func()

func (w writer) Write(p []byte) (int, error) {
	w()
	return len(p), nil
}

// TestAScriptThatCannotRunFailsTheWake checks that the log says why, and nothing of the
// fief's.
func TestAScriptThatCannotRunFailsTheWake(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	a := scripted(script.Burst)
	a.log = slog.New(slog.NewTextHandler(&out, nil))
	s := setup()
	s.Fief.Limits.MaxBuy = pln("123")
	core := agenttest.NewCore(t, s, a.wake)
	if err := core.Run(t.Context(), scheduled()); err == nil {
		t.Error("the wake should fail")
	}
	if log := out.String(); !strings.Contains(log, script.ErrUnfit.Error()) || strings.Contains(log, "123") {
		t.Errorf("log = %q", log)
	}
}

// gateway is a submitter whose answers the test gives, by the number of the call.
type gateway struct {
	mu     sync.Mutex
	ids    []string
	answer func(ctx context.Context, call int) error
}

func (g *gateway) Submit(ctx context.Context, in *openfief.NewIntent) (*agentv1.Intent, error) {
	g.mu.Lock()
	g.ids = append(g.ids, in.ID)
	call := len(g.ids)
	g.mu.Unlock()
	return &agentv1.Intent{}, g.answer(ctx, call)
}

// TestALostAnswer checks that the same intent is sent again under its ID, that the ID
// being taken is good news, and that it gives up after three times.
func TestALostAnswer(t *testing.T) {
	t.Parallel()
	taken := &openfief.IntentRefusedError{Refusal: agentv1.IntentRefusal_INTENT_REFUSAL_ID_TAKEN}
	tests := map[string]struct {
		answers []error
		want    error
	}{
		"it arrived":             {[]error{errLost, taken}, nil},
		"it hadn't arrived":      {[]error{errLost, errLost, nil}, nil},
		"the core couldn't tell": {[]error{fmt.Errorf("submit an intent: %w", connect.NewError(connect.CodeUnavailable, errLost)), taken}, nil},
		"no answer ever came":    {[]error{errLost, errLost, errLost}, errLost},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := &gateway{answer: func(_ context.Context, call int) error { return tt.answers[call-1] }}
			err := scripted(script.Trade).send(t.Context(), g, &script.Plan{Intents: []*openfief.NewIntent{{ID: "a-1"}}})
			if !errors.Is(err, tt.want) {
				t.Errorf("send = %v, want %v", err, tt.want)
			}
			if got, want := strings.Join(g.ids, " "), strings.TrimSpace(strings.Repeat("a-1 ", len(tt.answers))); got != want {
				t.Errorf("it sent %q, want %q", got, want)
			}
		})
	}
}

// TestBurstIsAtOnce answers no intent until all 50 have been sent, and TestStop ends a
// wake in which none is ever answered.
func TestBurstIsAtOnce(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		const n = 50
		all := make(chan struct{})
		g := &gateway{answer: func(ctx context.Context, call int) error {
			if call == n {
				close(all)
			}
			select {
			case <-all:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}}
		ctx, stop := context.WithTimeout(t.Context(), time.Minute)
		defer stop()
		if err := scripted(script.Burst).send(ctx, g, &script.Plan{AtOnce: true, Intents: numbered(n)}); err != nil {
			t.Errorf("send = %v", err)
		}
	})
}

func TestStop(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		ctx, stop := context.WithCancel(t.Context())
		g := &gateway{answer: func(ctx context.Context, _ int) error {
			<-ctx.Done()
			return ctx.Err()
		}}
		done := make(chan error, 1)
		go func() { done <- scripted(script.Burst).send(ctx, g, &script.Plan{AtOnce: true, Intents: numbered(50)}) }()
		synctest.Wait()
		stop()
		synctest.Wait()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) || len(g.ids) != 50 {
				t.Errorf("send = %v after %d calls, want it cancelled after 50", err, len(g.ids))
			}
		default:
			t.Error("it goes on after a stop")
		}
	})
}

func numbered(n int) []*openfief.NewIntent {
	out := make([]*openfief.NewIntent, 0, n)
	for i := range n {
		out = append(out, &openfief.NewIntent{ID: fmt.Sprintf("a-%d", i)})
	}
	return out
}
