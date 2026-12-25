package app_test

import (
	"testing"

	"github.com/arkadiuss/openfief/internal/attention"
	"github.com/arkadiuss/openfief/internal/views/app/answer"
	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// TestAgentTradingItemsHaveATitle checks that no kind of agent trading shows its raw name,
// or another's title.
func TestAgentTradingItemsHaveATitle(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, k := range attention.TradingKinds() {
		title := answer.ItemTitle(&viewsv1.AttentionItem{Kind: string(k), Subject: "account-1/x"})
		if title == answer.KindLabel(string(k)) || seen[title] {
			t.Errorf("%s has the title %q", k, title)
		}
		seen[title] = true
	}
}
