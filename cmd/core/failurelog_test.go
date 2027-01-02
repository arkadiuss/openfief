package main

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/arkadiuss/openfief/internal/identity"
)

// TestCommandFailures checks what core's last log line says of a failure: a fixed text, or else
// the failure's type and SQLSTATE, never the database's message.
func TestCommandFailures(t *testing.T) {
	t.Parallel()
	quoting := &pgconn.PgError{Code: "22P02", Message: `invalid input syntax for type numeric: "1234.56"`}
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "a database error that quotes a value", err: fmt.Errorf("migrating: %w", quoting),
			want: "unclassified error of type *pgconn.PgError, SQLSTATE 22P02",
		},
		{
			name: "one joined after a fixed text", err: errors.Join(errSpiceDBSilent, quoting),
			want: errSpiceDBSilent.Error() + ", SQLSTATE 22P02",
		},
		{
			name: "a link for a host that isn't allowed", err: fmt.Errorf("enroll-link: %w: https://dev.example.com", identity.ErrOriginNotAllowed),
			want: "origin not allowed: add it to OPENFIEF_AUTH_ORIGINS (docs/guides/expose.md)",
		},
		{name: "a setting that is wrong", err: fmt.Errorf("serve: %w", errBadTrading), want: errBadTrading.Error()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := commandFailure(tt.err); got != tt.want {
				t.Errorf("commandFailure() = %q, want %q", got, tt.want)
			}
		})
	}
}
