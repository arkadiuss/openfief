package connectapi_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/modelrouter"
	"github.com/arkadiuss/openfief/internal/modelrouter/app"
	"github.com/arkadiuss/openfief/internal/modelrouter/connectapi"
	modelsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1/modelsv1connect"
)

// opinionsFixture serves the settings' service over one store with opinions
// off.
type opinionsFixture struct {
	settings modelsv1connect.ModelSettingsServiceClient
	store    *memStore
}

func newOpinionsFixture(t *testing.T, demo bool) *opinionsFixture {
	t.Helper()
	store := &memStore{s: modelrouter.Settings{Switch: modelrouter.Switch{Enabled: true, Toggles: map[modelrouter.Feature]bool{modelrouter.FeatureAsk: true}}}}
	mux := http.NewServeMux()
	mux.Handle(connectapi.NewSettings(app.NewSettings(store, owners{}).WithDemo(demo), passThrough{}, slog.New(slog.DiscardHandler)))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return &opinionsFixture{store: store, settings: modelsv1connect.NewModelSettingsServiceClient(srv.Client(), srv.URL)}
}

func TestOwnerTurnsOpinionsOnAndOffAndSettingsSayIt(t *testing.T) {
	t.Parallel()
	f := newOpinionsFixture(t, false)
	ctx := t.Context()
	get := func() *modelsv1.GetModelSettingsResponse {
		resp, err := f.settings.GetModelSettings(ctx, connect.NewRequest(&modelsv1.GetModelSettingsRequest{Origin: "o", SessionToken: "owner"}))
		if err != nil {
			t.Fatalf("GetModelSettings: %v", err)
		}
		return resp.Msg
	}
	if get().GetOpinionsEnabled() || get().GetDemo() {
		t.Fatalf("settings = %v, want opinions off by default and no demo", get())
	}
	if _, err := f.settings.SetOpinionsEnabled(ctx, connect.NewRequest(&modelsv1.SetOpinionsEnabledRequest{Origin: "o", SessionToken: "owner", Enabled: true})); err != nil {
		t.Fatalf("SetOpinionsEnabled(on): %v", err)
	}
	if !get().GetOpinionsEnabled() {
		t.Error("opinions are not on after turning them on")
	}
	if _, err := f.settings.SetOpinionsEnabled(ctx, connect.NewRequest(&modelsv1.SetOpinionsEnabledRequest{Origin: "o", SessionToken: "owner"})); err != nil {
		t.Fatalf("SetOpinionsEnabled(off): %v", err)
	}
	if get().GetOpinionsEnabled() {
		t.Error("opinions are on after turning them off")
	}
}

func TestOnlyTheOwnerTurnsOpinionsOnAndNeverADemo(t *testing.T) {
	t.Parallel()
	for token, want := range map[string]connect.Code{"": connect.CodeUnauthenticated, "read": connect.CodePermissionDenied} {
		f := newOpinionsFixture(t, false)
		_, err := f.settings.SetOpinionsEnabled(t.Context(), connect.NewRequest(&modelsv1.SetOpinionsEnabledRequest{Origin: "o", SessionToken: token, Enabled: true}))
		if connect.CodeOf(err) != want || f.store.s.Opinions {
			t.Errorf("SetOpinionsEnabled with %q = %v, stored %v; want %v and nothing stored", token, err, f.store.s.Opinions, want)
		}
	}
	f := newOpinionsFixture(t, true)
	_, err := f.settings.SetOpinionsEnabled(t.Context(), connect.NewRequest(&modelsv1.SetOpinionsEnabledRequest{Origin: "o", SessionToken: "owner", Enabled: true}))
	if connect.CodeOf(err) != connect.CodeFailedPrecondition || f.store.s.Opinions {
		t.Errorf("SetOpinionsEnabled(on) on a demo = %v, stored %v; want failed_precondition and nothing stored", err, f.store.s.Opinions)
	}
	resp, err := f.settings.GetModelSettings(t.Context(), connect.NewRequest(&modelsv1.GetModelSettingsRequest{Origin: "o", SessionToken: "owner"}))
	if err != nil || !resp.Msg.GetDemo() {
		t.Errorf("GetModelSettings on a demo = %v, %v; want demo set", resp, err)
	}
}
