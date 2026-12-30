package gus_test

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/arkadiuss/openfief/internal/valuation/gus"
)

// paceClock is a clock that moves only when the client waits.
type paceClock struct {
	mu   sync.Mutex
	now  time.Time
	sent []time.Time
	err  error
}

func (c *paceClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *paceClock) Wait(_ context.Context, d time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
	return c.err
}

// RoundTrip answers every request with nothing published and notes when it
// was sent.
func (c *paceClock) RoundTrip(r *http.Request) (*http.Response, error) {
	c.mu.Lock()
	c.sent = append(c.sent, c.now)
	c.mu.Unlock()
	return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody, Request: r}, nil
}

// TestClientPacesRequests checks that requests in a row stay under GUS's
// limit of 5 a second, that one after a pause waits for nothing, and that a
// request whose context ends while it waits is never sent.
func TestClientPacesRequests(t *testing.T) {
	t.Parallel()
	clock := &paceClock{now: time.Date(2026, time.March, 2, 6, 0, 0, 0, time.UTC)}
	c := gus.New(&http.Client{Transport: clock}, gus.DefaultBaseURL, gus.WithClock(clock.Now, clock.Wait))
	for year := range 12 {
		if _, err := c.CPI(t.Context(), 2013+year); err != nil {
			t.Fatalf("CPI: %v", err)
		}
	}
	for i := 5; i < len(clock.sent); i++ {
		if d := clock.sent[i].Sub(clock.sent[i-5]); d <= time.Second {
			t.Errorf("requests %d to %d were sent within %s, more than 5 a second", i-4, i+1, d)
		}
	}
	idle := clock.Now().Add(time.Minute)
	clock.now = idle
	if _, err := c.CPI(t.Context(), 2025); err != nil || !clock.sent[len(clock.sent)-1].Equal(idle) {
		t.Errorf("a request after a pause was sent at %s (%v), want at once, %s", clock.sent[len(clock.sent)-1], err, idle)
	}
	clock.err = context.Canceled
	if _, err := c.CPI(t.Context(), 2026); !errors.Is(err, context.Canceled) || len(clock.sent) != 13 {
		t.Errorf("a canceled wait = %v after %d requests, want context.Canceled after 13", err, len(clock.sent))
	}
}
