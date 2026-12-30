package answer

import (
	"testing"

	viewsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/views/v1"
)

// TestLoadingItem checks the title and the pill of an item about data that is
// still loading, in each state, beside those of a gap that is one.
func TestLoadingItem(t *testing.T) {
	t.Parallel()
	const (
		open  = viewsv1.AttentionItemState_ATTENTION_ITEM_STATE_OPEN
		acked = viewsv1.AttentionItemState_ATTENTION_ITEM_STATE_ACKNOWLEDGED
		done  = viewsv1.AttentionItemState_ATTENTION_ITEM_STATE_RESOLVED
	)
	tests := []struct {
		name        string
		state       viewsv1.AttentionItemState
		loading     bool
		title, word string
		tone        Tone
	}{
		{"loading", open, true, "Market data is still loading", "Loading", ToneNeutral},
		{"loading, acknowledged", acked, true, "Market data is still loading", "Acknowledged", ToneNeutral},
		{"loaded", done, true, "Market data was still loading", "Done", ToneOK},
		{"stopped", open, false, "Market data stopped arriving", "Needs you", ToneWarn},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			it := &viewsv1.AttentionItem{Kind: "market-data-gap", Subject: "acc-1/index_readings/cpi", State: tt.state, Loading: tt.loading}
			word, tone := ItemStatus(it)
			if got := ItemTitle(it); got != tt.title || word != tt.word || tone != tt.tone {
				t.Errorf("title %q, pill %q in tone %d; want %q, %q, %d", got, word, tone, tt.title, tt.word, tt.tone)
			}
		})
	}
}
