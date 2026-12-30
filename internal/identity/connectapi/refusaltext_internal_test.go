package connectapi

import (
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/identity"
	"github.com/arkadiuss/openfief/internal/identity/app"
)

// TestRefusalTexts checks what a person reads of a refused enrollment link, the
// same whatever is wrong with it, and of a script token that wasn't made, with
// the codes of the classes they belong to.
func TestRefusalTexts(t *testing.T) {
	t.Parallel()
	const link = "This link can't be used: it was used already, has expired or is for another address."
	wrapped := func(reason error) error {
		return fmt.Errorf("%w: %w: %w", app.ErrForbidden, app.ErrEnrollmentLink, reason)
	}
	tests := []struct {
		name string
		err  error
		code connect.Code
		want string
	}{
		{"a spent link", wrapped(identity.ErrEnrollmentCodeUsed), connect.CodePermissionDenied, link},
		{"an expired link", wrapped(identity.ErrEnrollmentCodeExpired), connect.CodePermissionDenied, link},
		{"a link for another address", wrapped(identity.ErrEnrollmentCodeWrongOrigin), connect.CodePermissionDenied, link},
		{"anything else forbidden", app.ErrForbidden, connect.CodePermissionDenied, "Sign in as the owner."},
		{"a grant not in force yet", app.ErrGrantNotProjected, connect.CodeUnavailable, "The change is saved"},
		{"a token not made", fmt.Errorf("%w: %w", app.ErrTokenNotCreated, app.ErrGrantNotProjected), connect.CodeUnavailable, "The token wasn't created"},
		{"a token to revoke by hand", fmt.Errorf("%w: %w", app.ErrTokenLeft, app.ErrGrantNotProjected), connect.CodeUnavailable, "Revoke it in the list"},
		{"a token to revoke by hand of something gone", fmt.Errorf("%w: %w", app.ErrTokenLeft, app.ErrNotFound), connect.CodeUnavailable, "Revoke it in the list"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := toConnectError(t.Context(), slog.New(slog.DiscardHandler), tt.err)
			if got.Code() != tt.code || !strings.Contains(got.Message(), tt.want) {
				t.Errorf("toConnectError = %v, want %s with %q", got, tt.code, tt.want)
			}
		})
	}
}
