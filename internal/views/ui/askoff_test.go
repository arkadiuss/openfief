package ui

import (
	"net/http"
	"testing"

	modelsapp "github.com/arkadiuss/openfief/internal/modelrouter/app"
)

// TestAskBoxSaysThatAIAnswersAreOff checks the line under the Ask box's field (D-312):
// while no model answers, the owner gets the link to the setting and a viewer reads that
// only the owner can turn them on; with a model, or when the core can't say, it isn't there.
func TestAskBoxSaysThatAIAnswersAreOff(t *testing.T) {
	t.Parallel()
	const off, link, viewers = "AI answers are off.", `<a href="/settings/models">Turn them on in Settings</a>`, "Only the owner can turn them on."
	tests := []struct {
		name, session string
		mod           func(f *fakeAskModel)
		want, wantNot []string
	}{
		{"the owner", ownerSession, func(*fakeAskModel) {}, []string{"Answers commands from your own record. " + off, link}, []string{viewers}},
		{"a viewer", readSession, func(*fakeAskModel) {}, []string{"Answers commands from the record shared with you. " + off, viewers}, []string{link}},
		{"a model answers", ownerSession, func(f *fakeAskModel) { f.turnOn("T0", "T2") }, nil, []string{off, link}},
		{"the core can't say", ownerSession, func(f *fakeAskModel) { f.availableErr = modelsapp.ErrNoAnswer }, nil, []string{off, link}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			tt.mod(h.askModel)
			rec := h.serve(t, withSession(request(http.MethodGet, "/", ""), tt.session))
			wantStatus(t, rec, http.StatusOK)
			wantBody(t, rec, tt.want...)
			wantNoBody(t, rec, tt.wantNot...)
		})
	}
}
