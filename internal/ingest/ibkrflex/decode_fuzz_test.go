package ibkrflex_test

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"testing"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/ingest/ibkrflex"
	"github.com/arkadiuss/openfief/internal/ledger"
)

// FuzzMap: whatever the bytes, Map doesn't panic, refuses the statement with ErrMalformed or
// ErrTooLarge or books entries that pass the ledger's validation, and never books from more
// bytes or elements than its limits allow. The seeds are the made-up statements of testdata.
func FuzzMap(f *testing.F) {
	for _, name := range []string{"activity.xml", "opening.xml"} {
		seed, err := fs.ReadFile(os.DirFS("testdata"), name)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(seed, false)
		f.Add(seed, true)
	}
	f.Add([]byte(`<FlexQueryResponse/>`), false)
	m := ibkrflex.Mapper{
		Accounts: map[string]ledger.AccountID{"U0000000": "ibkr"},
		Limits:   ibkrflex.Limits{MaxBytes: 32 << 10, MaxDepth: 8, MaxElements: 200, MaxAttrs: 120, MaxAttrLen: 128},
	}
	f.Fuzz(func(t *testing.T, data []byte, opening bool) {
		mode := ingest.ModeTransactions
		if opening {
			mode = ingest.ModeOpening
		}
		out, err := m.Map(bytes.NewReader(data), mode)
		if err != nil {
			if !errors.Is(err, ibkrflex.ErrMalformed) && !errors.Is(err, ibkrflex.ErrTooLarge) {
				t.Fatalf("refused with another error: %v", err)
			}
			return
		}
		checkBooked(t, &out, len(data), m.Limits)
	})
}

// checkBooked fails t unless a statement of size bytes that was taken is within limits and its
// entries pass the ledger's validation.
func checkBooked(t *testing.T, out *ingest.Mapping, size int, limits ibkrflex.Limits) {
	t.Helper()
	// A row books four entries at most, such as a trade with its fee and taxes.
	if n := len(out.Transactions) + len(out.Assertions); int64(size) > limits.MaxBytes || n > 4*limits.MaxElements {
		t.Fatalf("%d bytes made %d entries", size, n)
	}
	for i := range out.Transactions {
		if err := out.Transactions[i].Validate(); err != nil {
			t.Fatalf("transaction %d doesn't validate: %v", i, err)
		}
	}
	for i := range out.Assertions {
		if err := out.Assertions[i].Validate(); err != nil {
			t.Fatalf("assertion %d doesn't validate: %v", i, err)
		}
	}
}
