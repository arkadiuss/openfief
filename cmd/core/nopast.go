//go:build !demohistory

package main

import (
	"context"
	"log/slog"
)

// pastPlayer returns nil: a core that is released plays no past. Only the seed run's own build does,
// which has the tag demohistory.
func pastPlayer() func(ctx context.Context, args []string, getenv func(string) string, log *slog.Logger) error {
	return nil
}

// pastFailures are none: a released core plays no past.
func pastFailures() []error { return nil }
