package connectapi

import (
	"fmt"
	"testing"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/kernel"
	ledgerapp "github.com/arkadiuss/openfief/internal/ledger/app"
)

// TestAnAccountDeletedMeanwhile checks that an upload, a bond lot and a ticker
// whose account is deleted while they are booked answer that it is gone, and
// not as a fault of OpenFief's.
func TestAnAccountDeletedMeanwhile(t *testing.T) {
	t.Parallel()
	err := fmt.Errorf("importing: %w: acc-gone", ledgerapp.ErrUnknownAccount)
	for name, code := range map[string]func(error) (connect.Code, bool){"an upload": uploadCode, "a bond lot": bondLotCode, "a ticker": tickerCode} {
		if got, refused := code(err); !refused || got != connect.CodeNotFound {
			t.Errorf("the code of %s = %v, %t; want NOT_FOUND", name, got, refused)
		}
	}
	if got := kernel.PublicTextOf(err); got == kernel.TextFailed || got == "" {
		t.Errorf("the text = %q, want one that says the account is gone", got)
	}
}
