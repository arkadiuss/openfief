package identity

import (
	"testing"

	"github.com/arkadiuss/openfief/internal/kernel"
)

// TestRecordIDIsTheKernels checks that identity takes the same IDs as the kernel, by which
// the other contexts refuse one before it gets here: what they propose can be approved.
func TestRecordIDIsTheKernels(t *testing.T) {
	t.Parallel()
	long := make([]byte, maxRecordIDLen+1)
	for i := range long {
		long[i] = 'a'
	}
	const letters = 0x250
	ids := append(make([]string, 0, 3*letters+8), SecretPrefix+"x1", SessionPrefix+"x1", EnrollmentPrefix+"x1", "", string(long), string(long[1:]), "account-1", "A_b.c-1")
	for c := range rune(letters) {
		ids = append(ids, string(c), "a"+string(c), string(c)+"a")
	}
	for _, s := range ids {
		if isPlainRecordID(s) != kernel.IsRecordID(s) {
			t.Errorf("%q is an ID here: %v, and to the kernel: %v", s, isPlainRecordID(s), kernel.IsRecordID(s))
		}
	}
}
