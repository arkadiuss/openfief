package kernel_test

import (
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// TestIsRecordID checks which texts are a record's ID.
func TestIsRecordID(t *testing.T) {
	t.Parallel()
	for s, want := range map[string]bool{
		"a": true, "00000000000000a1": true, "Agent_1.b-2": true, strings.Repeat("a", 128): true,
		"": false, strings.Repeat("a", 129): false, "-a": false, ".a": false, "_a": false,
		"a b": false, "a\nLease: 1 PLN": false, "a\x00": false, "a\u200bb": false, "a\u202eb": false, "\u0430gent": false, "a/b": false, "a\"": false,
		"ofs_x1": false, "ofsess_x1": false, "ofenroll_x1": false, "ofs": true, "ofsx_1": true, "a.ofs_x1": true,
	} {
		if got := kernel.IsRecordID(s); got != want {
			t.Errorf("IsRecordID(%q) = %v, want %v", s, got, want)
		}
	}
}
