package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/arkadiuss/openfief/internal/identity"
	identitypg "github.com/arkadiuss/openfief/internal/identity/postgres"
	valuationpg "github.com/arkadiuss/openfief/internal/valuation/postgres"
)

// errHeadsDown is the failure of a log that can't be read.
var errHeadsDown = errors.New("down")

// fakeHeads answers with a head or an error.
type fakeHeads struct {
	head identity.AuditHead
	err  error
}

func (f fakeHeads) AuditHead(context.Context) (identity.AuditHead, error) { return f.head, f.err }

// logLines returns the message and the head of each line in buf, as
// "message|head".
func logLines(t *testing.T, buf *bytes.Buffer) []string {
	t.Helper()
	var out []string
	for line := range strings.Lines(buf.String()) {
		var rec struct {
			Msg  string `json:"msg"`
			Head string `json:"head"`
		}
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("log line %q: %v", line, err)
		}
		out = append(out, rec.Msg+"|"+rec.Head)
	}
	return out
}

// TestAuditHeadWorkerWritesOneLine checks the daily line: the head as
// --expect-head takes it, a word for an empty log, and no line but an error,
// which River retries, when the log can't be read.
func TestAuditHeadWorkerWritesOneLine(t *testing.T) {
	t.Parallel()
	head := identity.AuditHead{ID: 12, Hash: identity.AuditHash{0xab}}
	for _, tc := range []struct {
		name  string
		heads fakeHeads
		want  []string
	}{
		{name: "a head", heads: fakeHeads{head: head}, want: []string{"audit head|12:ab" + strings.Repeat("0", 62)}},
		{name: "an empty log", want: []string{"audit head: the audit log is empty|"}},
		{name: "unreadable", heads: fakeHeads{err: errHeadsDown}},
	} {
		var buf bytes.Buffer
		w := auditHeadWorker{heads: tc.heads, log: slog.New(slog.NewJSONHandler(&buf, nil))}
		if err := w.Work(t.Context(), nil); !errors.Is(err, tc.heads.err) {
			t.Errorf("%s: Work = %v, want %v", tc.name, err, tc.heads.err)
		}
		if diff := cmp.Diff(tc.want, logLines(t, &buf)); diff != "" {
			t.Errorf("%s: the log (-want +got):\n%s", tc.name, diff)
		}
	}
}

// headReplica is a replica of the core's River client with the daily job, and
// its log.
type headReplica struct {
	client *river.Client[pgx.Tx]
	done   <-chan *river.Event
	log    *bytes.Buffer
}

// startAuditHead starts a River client over pool with the daily job, as a
// replica of the core has it, with a log of its own.
func startAuditHead(t *testing.T, pool *pgxpool.Pool) headReplica {
	t.Helper()
	var log bytes.Buffer
	job := auditHeadJob(identitypg.New(pool), slog.New(slog.NewJSONHandler(&log, nil)))
	workers := river.NewWorkers()
	if err := job.Register(workers); err != nil {
		t.Fatalf("registering the job: %v", err)
	}
	c, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Schema: valuationpg.RiverSchema, Workers: workers, Logger: quiet(), PeriodicJobs: job.Periodic,
		Queues: map[string]river.QueueConfig{job.Queue: {MaxWorkers: job.MaxWorkers}},
	})
	if err != nil {
		t.Fatalf("river.NewClient: %v", err)
	}
	done, cancel := c.Subscribe(river.EventKindJobCompleted)
	t.Cleanup(cancel)
	if err := c.Start(t.Context()); err != nil {
		t.Fatalf("starting the client: %v", err)
	}
	return headReplica{client: c, done: done, log: &log}
}

// stop stops the replica, after the job it is working, and returns its log's
// lines.
func (r headReplica) stop(t *testing.T) []string {
	t.Helper()
	if err := r.client.Stop(context.WithoutCancel(t.Context())); err != nil {
		t.Errorf("stopping a client: %v", err)
	}
	return logLines(t, r.log)
}

// jobDone waits until one of the two replicas has completed the day's job, and
// returns when that was due.
func jobDone(t *testing.T, one, two headReplica) time.Time {
	t.Helper()
	select {
	case e := <-one.done:
		return e.Job.ScheduledAt
	case e := <-two.done:
		return e.Job.ScheduledAt
	case <-time.After(time.Minute):
		t.Fatal("the day's job did not complete within a minute")
	}
	return time.Time{}
}

// TestAuditHeadIsLoggedOnceADay starts two replicas of the core's client and
// checks that one line leaves with the head the log has, from one of them; that
// the same UTC day takes no second job, as when a core restarts; and that the
// next day takes one.
func TestAuditHeadIsLoggedOnceADay(t *testing.T) {
	t.Parallel()
	f := newOutboxFixture(t)
	store := identitypg.New(f.pool)
	e := f.entry(t, "acc-1")
	if err := store.AppendAudit(t.Context(), e); err != nil {
		t.Fatalf("AppendAudit: %v", err)
	}
	head, err := store.AuditHead(t.Context())
	if err != nil || head.ID != e.Seq {
		t.Fatalf("AuditHead = %s, %v; want entry %d", head, err, e.Seq)
	}
	one, two := startAuditHead(t, f.pool), startAuditHead(t, f.pool)
	at := jobDone(t, one, two)
	for day, wantSkipped := range map[time.Time]bool{at: true, at.Add(auditHeadPeriod): false} {
		res, err := one.client.Insert(t.Context(), auditHeadArgs{}, &river.InsertOpts{ScheduledAt: day})
		if err != nil || res.UniqueSkippedAsDuplicate != wantSkipped {
			t.Errorf("a second job for %s: %+v, %v; want skipped %t", day.Format(time.DateOnly), res, err, wantSkipped)
		}
	}
	got := slices.Concat(one.stop(t), two.stop(t))
	if diff := cmp.Diff([]string{"audit head|" + head.String()}, got); diff != "" {
		t.Errorf("the lines of both replicas (-want +got):\n%s", diff)
	}
}
