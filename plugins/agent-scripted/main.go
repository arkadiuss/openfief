// Command agent-scripted is OpenFief's own scripted agent: an agent plugin (D-253)
// that calls no model and does one of a few fixed scripts. M1's criteria run it
// (D-233), and so does the public demo (D-263).
//
// The scripts are compiled in (package script), and the config picks one:
//
//		{"script": "trade"}
//
//	  - trade buys and sells day by day;
//	  - burst sends 50 intents at once, worth more than the lease together;
//	  - refusals sends one intent for each rule, which that rule alone denies;
//	  - resting keeps one order open that isn't filled soon.
//
// For refusals, lowTurnoverIsin names an instrument of the fief whose turnover is
// under its minimum, and unlisted one the fief may not buy, with a limit price near
// its quote: an agent can see neither. One image is installed under several names to
// run several scripts (D-48).
//
// It asks for no host and no Secret, as no agent may, and logs nothing of the fief's
// (GR-12).
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/arkadiuss/openfief/sdk/go/openfief"
)

func main() {
	os.Exit(serve())
}

// serve runs the agent until SIGTERM or an interrupt and returns its exit code.
func serve() int {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	if err := run(ctx, log); err != nil {
		log.Error("agent-scripted stopped", "error", openfief.LogSafe(err, errBadScript, errBadUnlisted))
		return 1
	}
	return 0
}

// run serves the agent until ctx is done.
func run(ctx context.Context, log *slog.Logger) error {
	var raw rawConfig
	if err := openfief.LoadConfig(&raw); err != nil {
		return fmt.Errorf("config: %w", err)
	}
	cfg, err := raw.parse()
	if err != nil {
		return err
	}
	log.Info("agent-scripted serving", "script", string(cfg.Script))
	a := &agent{cfg: cfg, log: log, retryAfter: retryAfter}
	if err := openfief.ServeAgent(ctx, a.wake); err != nil {
		return fmt.Errorf("agent-scripted: %w", err)
	}
	return nil
}
