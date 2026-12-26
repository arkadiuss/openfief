package main

import (
	"context"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	identityconnect "github.com/arkadiuss/openfief/internal/identity/connectapi"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// sweptLate is how long after the start the core says that it still keeps the view plugins
// out (grantsSwept.report), and how often it looks whether it does.
const sweptLate = time.Minute

// grantsSwept is how far this process has swept what view plugins hold. One that was
// uninstalled while the core was down, and another installed under its name, are found by the
// start's sweeps alone. Until both have succeeded a view plugin could read with the grants of
// the one before it, so none is let in (keepOut). The sweeps are tried again until they
// succeed (grantsStartup, startTheses), and with SpiceDB they are through only once it holds
// what the tables do.
type grantsSwept struct {
	accounts, theses atomic.Bool
}

// done reports whether both sweeps have succeeded. It never goes back.
func (s *grantsSwept) done() bool { return s.accounts.Load() && s.theses.Load() }

// keepOut returns next accepting a view plugin only once the grants are swept, and failing
// with kernel.ErrAuthzUnavailable for one until then. A token that next refuses is refused
// all the same. It is for the read API alone, where a view plugin reads by its own grants;
// a person's session and a script token are checked before it (readTokens).
func (s *grantsSwept) keepOut(next identityconnect.Callers) sweptCallers {
	return sweptCallers{next: next, swept: s}
}

// report logs, when the sweeps haven't succeeded within late, that view plugins are kept out,
// and later that they are let in. Why a sweep failed is logged where it did.
func (s *grantsSwept) report(ctx context.Context, late time.Duration, log *slog.Logger) {
	warned := false
	for paused(ctx, late) {
		switch {
		case s.done():
			if warned {
				log.Info("the view plugins' grants are checked: view plugins can read again")
			}
			return
		case !warned:
			warned = true
			log.Warn("the view plugins' grants could not be checked since the core started, so no view plugin can read; retrying",
				"grants_checked", s.accounts.Load(), "thesis_grants_checked", s.theses.Load())
		}
	}
}

// sweptCallers is identityconnect.Callers behind grantsSwept.keepOut; without next it
// refuses everyone.
type sweptCallers struct {
	next  identityconnect.Callers
	swept *grantsSwept
}

var _ identityconnect.Callers = sweptCallers{}

// VerifyCaller implements identityconnect.Callers.
func (c sweptCallers) VerifyCaller(ctx context.Context, token string) (string, error) {
	if c.next == nil {
		return "", identityconnect.ErrCallerRefused
	}
	plugin, err := c.next.VerifyCaller(ctx, token)
	if err != nil {
		return "", err //nolint:wrapcheck // the caller tells a refusal from a failure by it
	}
	if !c.swept.done() {
		return "", fmt.Errorf("the view plugins' grants aren't checked since the core started: %w", kernel.ErrAuthzUnavailable)
	}
	return plugin, nil
}
