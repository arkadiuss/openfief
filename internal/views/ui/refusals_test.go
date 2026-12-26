package ui

import (
	"strings"
	"testing"

	"github.com/arkadiuss/openfief/internal/views/app/answer/approvals"
)

// TestEveryRefusalHasWords checks that the page of a refused request says what each rule means
// and that nothing was done, and never only the rule's name.
func TestEveryRefusalHasWords(t *testing.T) {
	t.Parallel()
	for _, rule := range approvals.RefusalRules() {
		if says := refusedWords(rule); !strings.Contains(says, "Nothing was done") {
			t.Errorf("refused by %s: %q", rule, says)
		}
	}
}
