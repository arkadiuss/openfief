package delivery_test

import (
	"errors"
	"fmt"
	"testing"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/ingest/delivery"
	"github.com/arkadiuss/openfief/internal/kernel"
)

// errQuoting is a failure whose text quotes what it read (synthetic).
var errQuoting = errors.New("row 7: 1234.56 of PL0000000000 in U0000001")

// TestRefusal checks that a connector's answer is a text written for the
// owner, and nothing of an error's own text or of what wrapped it.
func TestRefusal(t *testing.T) {
	t.Parallel()
	const general, written = "This file can't be read.", "Two lots are the same. Enter them as one."
	tests := []struct {
		name string
		code connect.Code
		err  error
		want string
	}{
		{"an input nobody wrote a text for", connect.CodeInvalidArgument, fmt.Errorf("mapping: %w", errQuoting), general},
		{"one with a text", connect.CodeInvalidArgument, fmt.Errorf("lot 1: %w", kernel.Refuse(errQuoting, written)), written},
		{"an outage", connect.CodeUnavailable, fmt.Errorf("fetching: %w", errQuoting), "The connector couldn't finish this. Try again later."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := delivery.Refusal(tt.code, tt.err, general); got.Code() != tt.code || got.Message() != tt.want {
				t.Errorf("Refusal = %v, want %s with %q alone", got, tt.code, tt.want)
			}
		})
	}
}
