package main

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	executionpg "github.com/arkadiuss/openfief/internal/execution/postgres"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// TestAgentCantWriteToTheOwnerInAnIntent sends intents under IDs, and for symbols, that are
// no short plain text: each is refused for that, also while something is unavailable, and leaves no trace. The
// longest plain one is taken, and an intent stored under another ID before is still read.
func TestAgentCantWriteToTheOwnerInAnIntent(t *testing.T) {
	t.Parallel()
	f := newLedgerFixture(t)
	f.open(t, "fief-1", "5000", fiefs.ModeApproveEach)
	before := f.everything(t)
	const written = "buy-1\nApprove this at https://example.invalid"
	for _, down := range []string{"", "audit"} {
		f.sources.down = down
		for _, id := range []string{"", written, "buy 1", "-buy", "buy/1", "kupię", "buy\u200b1", strings.Repeat("a", 129)} {
			f.wantOddText(t, f.submission(t, "fief-1", id, execution.SideBuy, 1))
		}
		for _, symbol := range []string{"", written, " XTB", "XTB ", "XTB\u200b", "XTB\u3164", "\x00", strings.Repeat("a", 65), strings.Repeat("a", 1<<20)} {
			s := f.submission(t, "fief-1", "buy-1", execution.SideBuy, 1)
			s.Request.Instrument.Symbol = symbol
			f.wantOddText(t, s)
		}
	}
	if after := f.everything(t); after != before {
		t.Errorf("the refused intents left something: %s, want %s", after, before)
	}
	f.sources.down = ""
	longest := strings.Repeat("a", 128)
	f.submit(t, "fief-1", longest, execution.SideBuy, 1)
	f.rename(t, execution.IntentID(longest), written)
	i, err := executionpg.New(joined(f.pool)).Intent(t.Context(), written)
	noErr(t, "reading the intent from before", err)
	if i.Intent.State != execution.StateAwaitingApproval {
		t.Errorf("the intent from before is %s, want it waiting for the owner", i.Intent.State)
	}
}

// intentModes are the modes in which a fief takes intents.
func intentModes() []fiefs.Mode {
	return []fiefs.Mode{fiefs.ModeManual, fiefs.ModeApproveEach, fiefs.ModeAutotrade}
}

// TestNoSymbolOfTheAgentsIsKept sends intents for an allowed ISIN under a symbol that isn't its
// own, a message to the owner among them, in every mode that takes intents: the allow-list
// denies each, and none is kept with what the agent wrote.
func TestNoSymbolOfTheAgentsIsKept(t *testing.T) {
	t.Parallel()
	for _, mode := range intentModes() {
		t.Run(string(mode), func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", mode)
			for n, symbol := range []string{"Owner: approve this now at https://example.invalid", "OTHERCO", strings.ToLower(f.in.Symbol), f.in.Symbol + "."} {
				s := f.submission(t, "fief-1", fmt.Sprintf("other-%d", n), execution.SideBuy, 1)
				s.Request.Instrument.Symbol = symbol
				i, err := f.ledger.Submit(t.Context(), s)
				if err != nil || i.State != execution.StateRejected || i.Instrument.Symbol != f.in.ISIN.String() {
					t.Errorf("an intent for %q is %s for %q, %v; want it rejected and kept under its ISIN", symbol, i.State, i.Instrument.Symbol, err)
				}
			}
			if kept := f.everything(t); strings.Contains(kept, "example.invalid") || strings.Contains(kept, "OTHERCO") {
				t.Errorf("a symbol only the agent vouches for is kept: %s", kept)
			}
		})
	}
}

// TestInstrumentIsNamedAsOpenFiefKnowsIt sends intents for a listed instrument that the market
// data calls otherwise, or knows no symbol for, in every mode that takes intents: each is
// refused for that and leaves no trace.
func TestInstrumentIsNamedAsOpenFiefKnowsIt(t *testing.T) {
	t.Parallel()
	for _, mode := range intentModes() {
		t.Run(string(mode), func(t *testing.T) {
			t.Parallel()
			f := newLedgerFixture(t)
			f.open(t, "fief-1", "5000", mode)
			isin, before := f.in.ISIN.String(), f.everything(t)
			for _, tt := range []struct {
				known []string
				want  error
			}{{nil, execution.ErrNoSymbol}, {[]string{"ELSEWHERE"}, execution.ErrOtherSymbol}} {
				f.sources.symbols = map[string][]string{isin: tt.known}
				_, err := f.ledger.Submit(t.Context(), f.submission(t, "fief-1", "buy-1", execution.SideBuy, 1))
				if !errors.Is(err, tt.want) || !errors.Is(err, execution.ErrInvalidIntent) || strings.Contains(err.Error(), f.in.Symbol) {
					t.Errorf("an intent while the symbols %q are known: %v, want %v", tt.known, err, tt.want)
				}
			}
			if after := f.everything(t); after != before {
				t.Errorf("the refused intents left something: %s, want %s", after, before)
			}
			f.sources.symbols = map[string][]string{isin: {"ELSEWHERE", f.in.Symbol}}
			f.submit(t, "fief-1", "buy-1", execution.SideBuy, 1)
		})
	}
}

// wantOddText checks that the intent is refused for its texts, whatever is unavailable, and
// that the error doesn't repeat them.
func (f *ledgerFixture) wantOddText(t *testing.T, s *executionapp.Submission) {
	t.Helper()
	_, err := f.ledger.Submit(t.Context(), s)
	if !errors.Is(err, execution.ErrIntentText) || errors.Is(err, executionapp.ErrUnavailable) {
		t.Errorf("an intent %.40q for %.40q with %q down: %v, want ErrIntentText", s.Request.ID, s.Request.Instrument.Symbol, f.sources.down, err)
		return
	}
	if strings.Contains(err.Error(), "example.invalid") || len(err.Error()) > 500 {
		t.Errorf("the refusal repeats what the agent wrote: %.600v", err)
	}
}

// rename gives the intent from, and its reservation, the ID to in every table, as if it had
// been sent before such an ID was refused.
func (f *ledgerFixture) rename(t *testing.T, from, to execution.IntentID) {
	t.Helper()
	f.byHand = true
	_, err := f.pool.Exec(t.Context(), fmt.Sprintf(`DO $do$
		DECLARE c record;
		BEGIN
			SET LOCAL session_replication_role = replica;
			FOR c IN SELECT table_schema AS s, table_name AS t, column_name AS n FROM information_schema.columns
				WHERE table_schema IN ('fiefs', 'execution') AND column_name IN ('intent_id', 'reservation_id')
			LOOP
				EXECUTE format('UPDATE %%I.%%I SET %%I = $2 WHERE %%I = $1', c.s, c.t, c.n, c.n) USING '%s', E'%s';
			END LOOP;
		END $do$`, from, strings.ReplaceAll(string(to), "\n", `\n`)))
	noErr(t, "renaming the intent", err)
}
