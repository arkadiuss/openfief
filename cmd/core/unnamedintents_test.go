package main

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
	"github.com/arkadiuss/openfief/internal/fiefs"
)

// TestUnnamedIntentIsLogged has the market data call a listed instrument by another symbol,
// and by none: the core's log says so of the fief, with neither the instrument nor the symbol
// that the agent sent. It says nothing of an intent that is taken, or rejected.
func TestUnnamedIntentIsLogged(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.openWith(t, func(*fiefs.RuleSpec) {})
	var out bytes.Buffer
	taker := &unnamedIntents{next: f.ledger, log: slog.New(slog.NewTextHandler(&out, nil))}
	isin, own := f.in.ISIN.String(), f.in.Symbol
	s := f.submission(t, "fief-1", "buy-1", execution.SideBuy, 1)
	for _, tt := range []struct {
		known []string
		want  error
	}{{[]string{"ELSEWHERE"}, execution.ErrOtherSymbol}, {nil, execution.ErrNoSymbol}} {
		f.sources.symbols[isin] = tt.known
		out.Reset()
		if _, err := taker.Submit(t.Context(), s); !errors.Is(err, tt.want) {
			t.Errorf("an intent while %q is known: %v, want %v", tt.known, err, tt.want)
		}
		line := out.String()
		if !strings.Contains(line, "level=WARN") || !strings.Contains(line, "fief=fief-1") || !strings.Contains(line, tt.want.Error()) {
			t.Errorf("the log says %q, want a warning that names the fief and why", line)
		}
		for _, secret := range []string{isin, own, "ELSEWHERE", "buy-1"} {
			if strings.Contains(line, secret) {
				t.Errorf("the log says %q, which has %q", line, secret)
			}
		}
	}
	f.sources.symbols[isin] = []string{own}
	out.Reset()
	_, err := taker.Submit(t.Context(), s)
	noErr(t, "submitting", err)
	other := f.submission(t, "fief-1", "buy-2", execution.SideBuy, 1)
	other.Request.Instrument.Symbol = "OTHERCO"
	_, err = taker.Submit(t.Context(), other)
	noErr(t, "submitting for another listing", err)
	if out.Len() != 0 {
		t.Errorf("the log says %q of intents that were taken", out.String())
	}
}

// TestAnIDKeptUnderTheISINIsTakenForAnyListing sends an intent again after its rejection was
// kept with the ISIN in the symbol's place: as it was, and for another listing. The ID is
// taken both times, as any intent's is, whatever the intent sent again says, and the decision
// that is kept stays as it was.
func TestAnIDKeptUnderTheISINIsTakenForAnyListing(t *testing.T) {
	t.Parallel()
	f := newRuledFixture(t)
	f.openWith(t, func(*fiefs.RuleSpec) {})
	s := f.submission(t, "fief-1", "buy-1", execution.SideBuy, 1)
	own := s.Request.Instrument.Symbol
	s.Request.Instrument.Symbol = "OTHERCO"
	i, err := f.ledger.Submit(t.Context(), s)
	if err != nil || i.State != execution.StateRejected {
		t.Fatalf("an intent for another listing is %s, %v, want it rejected", i.State, err)
	}
	before := f.everything(t)
	for _, symbol := range []string{"OTHERCO", "ELSEWHERE", own, f.in.ISIN.String()} {
		s.Request.Instrument.Symbol = symbol
		if _, err := f.ledger.Submit(t.Context(), s); !errors.Is(err, executionapp.ErrIntentExists) {
			t.Errorf("the same ID for %s: %v, want ErrIntentExists", symbol, err)
		}
	}
	if after := f.everything(t); after != before {
		t.Errorf("sending it again left %s, want %s", after, before)
	}
}
