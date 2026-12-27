package main

import (
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/kernel"
	thesispg "github.com/arkadiuss/openfief/internal/thesis/postgres"
)

// TestIntentsNoneTakesNow sends intents that aren't taken whatever the fief's rules say: with
// agents switched off or the switch unreadable (D-212), also just as the intent would be stored,
// under a version of the thesis the fief never followed, and with no limit price. Nothing is
// stored or reserved, and the same intent is taken once nothing is in its way.
func TestIntentsNoneTakesNow(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		set  func(*ledgerFixture, *executionapp.Submission)
		want error
		code executionapp.AgentCode
	}{
		"agents off": {func(f *ledgerFixture, _ *executionapp.Submission) { f.sources.off = errAgentsToggleOff }, fiefsapp.ErrAgentsOff, executionapp.AgentUnavailable},
		"agents off by the time it is stored": {func(f *ledgerFixture, _ *executionapp.Submission) {
			f.sources.onMarket = func() { f.sources.off = errAgentsToggleOff }
		}, fiefsapp.ErrAgentsOff, executionapp.AgentUnavailable},
		"the switch can't be read":    {func(f *ledgerFixture, _ *executionapp.Submission) { f.sources.down = "switch" }, fiefsapp.ErrAgentsOff, executionapp.AgentUnavailable},
		"a version it never followed": {func(_ *ledgerFixture, s *executionapp.Submission) { s.Request.ThesisVersion = 2 }, execution.ErrThesisVersion, executionapp.AgentInvalid},
		"no version":                  {func(_ *ledgerFixture, s *executionapp.Submission) { s.Request.ThesisVersion = 0 }, execution.ErrThesisVersion, executionapp.AgentInvalid},
		"the versions can't be read":  {func(f *ledgerFixture, _ *executionapp.Submission) { f.sources.down = "versions" }, executionapp.ErrUnavailable, executionapp.AgentUnavailable},
		"no limit price":              {func(_ *ledgerFixture, s *executionapp.Submission) { s.Request.Limit = kernel.Money{} }, execution.ErrInvalidIntent, executionapp.AgentInvalid},
		"no limit price and no fee known": {func(_ *ledgerFixture, s *executionapp.Submission) {
			s.Request.Limit, s.MaxFee = kernel.Money{}, kernel.Money{}
		}, execution.ErrInvalidIntent, executionapp.AgentInvalid},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", fiefs.ModeAutotrade)
			s := f.submission(t, "fief-1", "buy-1", execution.SideBuy, 2)
			tt.set(f, s)
			_, err := f.ledger.Submit(t.Context(), s)
			if !errors.Is(err, tt.want) {
				t.Errorf("submitting: %v, want %v", err, tt.want)
			}
			if got := executionapp.ForAgent(s.Request.ID, nil, err).Code; got != tt.code {
				t.Errorf("the agent is told %s, want %s", got, tt.code)
			}
			if n, usage := one[int](t, f, "SELECT count(*)::int FROM execution.intent"), f.usage(t, "fief-1"); n != 0 || usage != "0 0 0 0" {
				t.Errorf("%d intents are stored, and fief-1 has %s in use, want nothing", n, usage)
			}
			f.sources.off, f.sources.down, f.sources.onMarket = nil, "", nil
			f.submit(t, "fief-1", "buy-1", execution.SideBuy, 2)
		})
	}
}

// TestOldAndNewVersionsOfTheThesis has the owner change the thesis of a fief with the parts that
// serve makes: its agent may act on the version from before and on the new one, and on none to come.
func TestOldAndNewVersionsOfTheThesis(t *testing.T) {
	t.Parallel()
	b, in := buildTradingOn(t), demoBank(t)
	b.loads(t)
	saves := func(base int, says string) {
		t.Helper()
		noErr(t, "saving the thesis", thesispg.New(joined(b.pool)).Save(t.Context(), fiefThesis, base, time.Now(), draftSaying(t, says), nil))
	}
	versions := func() []int {
		t.Helper()
		out, err := b.access.fiefs.ThesisVersions(t.Context(), "fief-1")
		noErr(t, "the versions", err)
		return out
	}
	saves(0, "Demand lasts.")
	b.opens(t, in)
	if got := versions(); len(got) != 1 || got[0] != 1 {
		t.Errorf("the fief followed %v, want version 1", got)
	}
	saves(1, "Demand grows.")
	if got := versions(); len(got) != 2 || got[1] != 2 {
		t.Errorf("after the change the fief followed %v, want versions 1 and 2", got)
	}
	noErr(t, "comparing the account", b.gateway.Run(t.Context()))
	for version, want := range map[int]error{1: nil, 2: nil, 3: execution.ErrThesisVersion} {
		s := b.asks(t, "fief-1", execution.IntentID("version-"+strconv.Itoa(version)), in)
		s.Request.ThesisVersion = version
		if _, err := b.intents.Submit(t.Context(), s); !errors.Is(err, want) {
			t.Errorf("an intent under version %d: %v, want %v", version, err, want)
		}
	}
}
