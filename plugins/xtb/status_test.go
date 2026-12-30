package main

import (
	"errors"
	"fmt"
	"testing"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/ingest/xtb"
)

// errQuoting is a failure whose text quotes what it read (synthetic).
var errQuoting = errors.New("row 7: 1234.56 of PL0000000000 in U0000001")

// unavailable is what a connector says of a failure of its own.
const unavailable = "The connector couldn't finish this. Try again later."

// TestStatusSendsWrittenSentences checks that the connector's answer, which the
// core shows the owner, is a text written for them, and that nothing of an
// error's own text or of what wrapped it gets through.
func TestStatusSendsWrittenSentences(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		code connect.Code
		err  error
		want string
	}{
		{"an error nobody wrote a text for", connect.CodeInvalidArgument, fmt.Errorf("mapping: %w", errQuoting), textRefused},
		{"an outage", connect.CodeUnavailable, fmt.Errorf("fetching: %w", errQuoting), unavailable},
		{"a fault", connect.CodeInternal, fmt.Errorf("writing: %w", errQuoting), unavailable},
		{"a file that is no workbook", connect.CodeInvalidArgument, fmt.Errorf("%w: %w", xtb.ErrNotWorkbook, errQuoting), "This isn't an .xlsx file OpenFief can read. Export the account's history from xStation again and upload that file unchanged."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := status(tt.code, tt.err)
			if got.Code() != tt.code || got.Message() != tt.want {
				t.Errorf("status = %v, want %s with %q alone", got, tt.code, tt.want)
			}
		})
	}
}
