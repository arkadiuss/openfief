package ui

import (
	"errors"
	"net/http"
	"testing"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// errThreeLeft is what the core says of an account it doesn't delete.
var errThreeLeft = errors.New("This account still has 3 transactions, so it can't be deleted. If they are bond lots entered by mistake, delete the lots first.") //nolint:staticcheck,revive // the owner's sentences, as the core sends them

// Errors without a text for the owner.
var (
	errNoWords = errors.New("")
	errDialed  = errors.New("dial tcp 192.0.2.1:8443: connection refused")
	errBroke   = errors.New("unexpected EOF")
)

func TestConnectMessage(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"the core's refusal", connect.NewWireError(connect.CodeFailedPrecondition, errThreeLeft), errThreeLeft.Error()},
		{"a refusal without a text", connect.NewWireError(connect.CodeFailedPrecondition, errNoWords), kernel.TextFailed.Error()},
		{"a connection that broke", connect.NewError(connect.CodeUnavailable, errDialed), kernel.TextFailed.Error()},
		{"no Connect error", errBroke, kernel.TextFailed.Error()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := connectMessage(tt.err); got != tt.want {
				t.Errorf("connectMessage = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestAnAccountInUseSaysWhy: the page shows the core's sentences as they are,
// with nothing before them.
func TestAnAccountInUseSaysWhy(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	rec := h.serve(t, withSession(form("/accounts/"+accountID+"/delete", "next=/accounts"), ownerSession))
	wantStatus(t, rec, http.StatusBadRequest)
	wantBody(t, rec, "This account still has 3 transactions, so it can&#39;t be deleted. If they are bond lots entered by mistake, delete the lots first.", `role="alert"`)
	wantNoBody(t, rec, "The core refused", "deleting account")
}
