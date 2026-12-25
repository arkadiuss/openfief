package main

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/arkadiuss/openfief/internal/execution"
	executionapp "github.com/arkadiuss/openfief/internal/execution/app"
)

// intentTaker takes an agent's intent: *executionapp.BudgetLedger.
type intentTaker interface {
	Submit(ctx context.Context, s *executionapp.Submission) (execution.Intent, error)
}

var _ intentTaker = (*executionapp.BudgetLedger)(nil)

// intentRefusals takes intents and counts those that weren't taken, by the code their agent
// is told. An intent over a full rate limit leaves no row, so this count is what shows
// whoever runs the install that an agent keeps sending. It carries the code alone and
// nothing an agent wrote. Nothing in serve makes one yet (docs/concepts/fiefs.md, "Not built
// yet").
type intentRefusals struct {
	next    intentTaker
	refused metric.Int64Counter
}

var _ intentTaker = (*intentRefusals)(nil)

// newIntentRefusals returns the intents that next takes, with those it refuses counted by
// meter.
func newIntentRefusals(next intentTaker, meter metric.Meter) (*intentRefusals, error) {
	refused, err := meter.Int64Counter("openfief.intents.refused",
		metric.WithDescription("Agents' intents that weren't taken, by the code their agent was told; one a rule rejected isn't among them"))
	if err != nil {
		return nil, fmt.Errorf("the metric of refused intents: %w", err)
	}
	return &intentRefusals{next: next, refused: refused}, nil
}

// Submit takes the intent, and counts it when it isn't taken.
func (r *intentRefusals) Submit(ctx context.Context, s *executionapp.Submission) (execution.Intent, error) {
	i, err := r.next.Submit(ctx, s)
	if err != nil {
		code := executionapp.ForAgent(s.Request.ID, nil, err).Code
		r.refused.Add(ctx, 1, metric.WithAttributes(attribute.String("code", string(code))))
	}
	return i, err //nolint:wrapcheck // it only counts
}
