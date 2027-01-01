package main

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// historyEvery is how often the trading's loops look whether the demo's past is complete.
const historyEvery = 5 * time.Second

// demoHistory returns how the trading learns whether the demo's past is complete, nil in a core
// that isn't a demo's, whose trading waits for nothing.
func demoHistory(pool *pgxpool.Pool, auth *authConfig) func(ctx context.Context) (bool, error) {
	if !auth.DemoSessions {
		return nil
	}
	return func(ctx context.Context) (bool, error) { return historyComplete(ctx, pool) }
}

// historyComplete says whether the demo marker is there and doesn't say history_complete = false:
// a marker that doesn't say, as cmd/demo-seed writes it when no history follows, has no past to wait for.
func historyComplete(ctx context.Context, pool *pgxpool.Pool) (bool, error) {
	if _, there, err := loadedDemo(pool)(ctx); err != nil || !there {
		return false, err
	}
	var complete bool
	if err := pool.QueryRow(ctx, `SELECT coalesce(bool_and(coalesce((to_jsonb(m)->>'history_complete')::boolean, true)), false)
		FROM demo.marker m WHERE demo`).Scan(&complete); err != nil {
		return false, fmt.Errorf("reading whether the demo's past is complete: %w", err)
	}
	return complete, nil
}

// untilComplete returns what says that a job waits: while complete says no. A nil complete never
// has one wait.
func untilComplete(complete func(ctx context.Context) (bool, error)) func(ctx context.Context) (bool, error) {
	if complete == nil {
		return nil
	}
	return func(ctx context.Context) (bool, error) {
		done, err := complete(ctx)
		return !done && err == nil, err
	}
}

// whileComplete calls run while complete says yes, looking every so often, until ctx ends. Once
// it says no, run's context ends, and run is called again when it says yes. While complete fails,
// what it said last stands. A nil complete always says yes.
func whileComplete(ctx context.Context, complete func(ctx context.Context) (bool, error), every time.Duration, quiet *quietFailures, run func(ctx context.Context)) {
	if complete == nil {
		run(ctx)
		return
	}
	stop, last := func() {}, false
	roundsOf(ctx, every, func(ctx context.Context) {
		now, err := complete(ctx)
		if err != nil {
			quiet.failed(ctx, "whether the demo's past is complete couldn't be read", err)
			return
		}
		if now == last {
			return
		}
		stop()
		stop, last = func() {}, now
		if now {
			stop = inBackground(ctx, run)
		}
	})
	stop()
}

// inBackground calls run, and returns what ends its context and waits for its return.
func inBackground(ctx context.Context, run func(ctx context.Context)) func() {
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { defer close(done); run(ctx) }()
	return func() { cancel(); <-done }
}
