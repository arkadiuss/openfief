// Package connectapi serves the modelrouter context's ModelSettingsService
// (openfief.modelrouter.v1) over Connect RPC to view plugins (docs/DESIGN.md
// D-212, D-205, D-206), and translates its messages to and from the domain.
package connectapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"

	"connectrpc.com/connect"

	"github.com/arkadiuss/openfief/internal/kernel"
	"github.com/arkadiuss/openfief/internal/modelrouter"
	"github.com/arkadiuss/openfief/internal/modelrouter/app"
	modelsv1 "github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1"
	"github.com/arkadiuss/openfief/sdk/go/gen/openfief/models/v1/modelsv1connect"
)

// maxRequestBytes caps one request's body.
const maxRequestBytes = 1 << 20

// NewSettings returns the ModelSettingsService's path and HTTP handler over
// settings, with callers in front of every call to admit view plugins only,
// logging to log.
func NewSettings(settings *app.Settings, callers connect.Interceptor, log *slog.Logger) (string, http.Handler) {
	return modelsv1connect.NewModelSettingsServiceHandler(&settingsService{settings: settings, log: log},
		connect.WithInterceptors(callers), connect.WithReadMaxBytes(maxRequestBytes))
}

// settingsService implements modelsv1connect.ModelSettingsServiceHandler.
type settingsService struct {
	settings *app.Settings
	log      *slog.Logger
}

// GetModelSettings returns the switch, the toggles, the routes and the
// tiers' allowed models to the owner.
func (s *settingsService) GetModelSettings(ctx context.Context, req *connect.Request[modelsv1.GetModelSettingsRequest]) (*connect.Response[modelsv1.GetModelSettingsResponse], error) {
	got, err := s.settings.Owner(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	out := &modelsv1.GetModelSettingsResponse{AgentsEnabled: got.Switch.Enabled, OpinionsEnabled: got.Opinions, Demo: s.settings.Demo()}
	for _, f := range modelrouter.Features() {
		out.Features = append(out.Features, &modelsv1.FeatureToggle{Feature: string(f), Enabled: got.Switch.Toggles[f]})
	}
	for _, role := range modelrouter.Roles() {
		out.Routes = append(out.Routes, &modelsv1.Route{Role: string(role), Models: refStrings(got.Routes[role].Models)})
	}
	for _, tier := range modelrouter.DataTiers() {
		out.Tiers = append(out.Tiers, &modelsv1.TierModels{Tier: string(tier), Models: refStrings(got.Policy[tier])})
	}
	broken, err := s.settings.BrokenRoutes(ctx)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	for _, p := range broken {
		out.Broken = append(out.Broken, &modelsv1.BrokenEntry{Role: string(p.Role), Model: p.Model.String(), Reason: string(p.Reason)})
	}
	return connect.NewResponse(out), nil
}

// ListModelProviders returns the model-provider instances with their terms
// and models to the owner.
func (s *settingsService) ListModelProviders(ctx context.Context, req *connect.Request[modelsv1.ListModelProvidersRequest]) (*connect.Response[modelsv1.ListModelProvidersResponse], error) {
	got, err := s.settings.Providers(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	out := &modelsv1.ListModelProvidersResponse{Providers: make([]*modelsv1.ModelProvider, 0, len(got))}
	for i := range got {
		out.Providers = append(out.Providers, providerTo(&got[i]))
	}
	return connect.NewResponse(out), nil
}

// providerTo translates a provider for the owner.
func providerTo(p *app.Provider) *modelsv1.ModelProvider {
	out := &modelsv1.ModelProvider{Instance: p.Instance, Available: p.Available}
	if !p.Available {
		return out
	}
	out.Location = modelsv1.Location_LOCATION_THIRD_PARTY_CLOUD
	if p.Terms.Location == modelrouter.LocationOwnerHardware {
		out.Location = modelsv1.Location_LOCATION_OWNER_HARDWARE
	}
	out.Retention = &modelsv1.Retention{Days: p.Terms.RetentionDays, MayTrain: p.Terms.MayTrain}
	for i := range p.Models {
		m := &p.Models[i]
		e := &modelsv1.ModelEntry{
			Id: m.ID, ContextTokens: m.ContextTokens, MaxOutputTokens: m.MaxOutputTokens,
			ToolCalling: m.ToolCalling, StructuredOutput: m.StructuredOut,
		}
		if m.HasPrice {
			e.InputPrice, e.OutputPrice, e.PriceCurrency = m.InputPrice.String(), m.OutputPrice.String(), m.PriceCurrency.String()
		}
		out.Models = append(out.Models, e)
	}
	return out
}

// SetAgentsEnabled turns the one switch on or off.
func (s *settingsService) SetAgentsEnabled(ctx context.Context, req *connect.Request[modelsv1.SetAgentsEnabledRequest]) (*connect.Response[modelsv1.SetAgentsEnabledResponse], error) {
	if err := s.settings.SetEnabled(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken(), req.Msg.GetEnabled()); err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&modelsv1.SetAgentsEnabledResponse{}), nil
}

// SetFeatureEnabled turns one feature's toggle on or off.
func (s *settingsService) SetFeatureEnabled(ctx context.Context, req *connect.Request[modelsv1.SetFeatureEnabledRequest]) (*connect.Response[modelsv1.SetFeatureEnabledResponse], error) {
	err := s.settings.SetFeature(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken(), req.Msg.GetFeature(), req.Msg.GetEnabled())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&modelsv1.SetFeatureEnabledResponse{}), nil
}

// SetOpinionsEnabled turns the Ask box's opinions on or off.
func (s *settingsService) SetOpinionsEnabled(ctx context.Context, req *connect.Request[modelsv1.SetOpinionsEnabledRequest]) (*connect.Response[modelsv1.SetOpinionsEnabledResponse], error) {
	if err := s.settings.SetOpinions(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken(), req.Msg.GetEnabled()); err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&modelsv1.SetOpinionsEnabledResponse{}), nil
}

// SetRoute sets a role's primary model and fallbacks.
func (s *settingsService) SetRoute(ctx context.Context, req *connect.Request[modelsv1.SetRouteRequest]) (*connect.Response[modelsv1.SetRouteResponse], error) {
	err := s.settings.SetRoute(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken(), req.Msg.GetRole(), req.Msg.GetModels())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&modelsv1.SetRouteResponse{}), nil
}

// SetTierModels sets the models allowed to receive a data tier.
func (s *settingsService) SetTierModels(ctx context.Context, req *connect.Request[modelsv1.SetTierModelsRequest]) (*connect.Response[modelsv1.SetTierModelsResponse], error) {
	err := s.settings.SetDataTierModels(ctx, req.Msg.GetOrigin(), req.Msg.GetSessionToken(), req.Msg.GetTier(), req.Msg.GetModels())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return connect.NewResponse(&modelsv1.SetTierModelsResponse{}), nil
}

// fail answers err: a refusal with its code and the text its error has for the
// owner, never the error's own text, and anything else as internal. The log
// gets what LogSafe says of it.
func (s *settingsService) fail(ctx context.Context, err error) *connect.Error {
	if code, refused := settingsCode(err); refused {
		s.log.LogAttrs(ctx, slog.LevelInfo, "models settings call refused", slog.String("code", code.String()), slog.String("error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded)))
		return connect.NewError(code, kernel.PublicTextOf(err))
	}
	s.log.LogAttrs(ctx, slog.LevelError, "models settings call failed", slog.String("error", kernel.LogSafe(err, context.Canceled, context.DeadlineExceeded)))
	return connect.NewError(connect.CodeInternal, kernel.TextFailed)
}

// settingsCode returns the Connect code of a refusal, or false for a failure
// nobody expected.
func settingsCode(err error) (connect.Code, bool) {
	switch {
	case errors.Is(err, app.ErrNoSession):
		return connect.CodeUnauthenticated, true
	case errors.Is(err, app.ErrNotOwner):
		return connect.CodePermissionDenied, true
	case errors.Is(err, kernel.ErrAuditUnavailable):
		return connect.CodeUnavailable, true
	case errors.Is(err, app.ErrInvalidInput):
		return connect.CodeInvalidArgument, true
	case errors.Is(err, app.ErrFeatureNotBuilt):
		return connect.CodeFailedPrecondition, true
	case errors.Is(err, app.ErrOpinionsOnDemo):
		return connect.CodeFailedPrecondition, true
	}
	return 0, false
}

// refStrings spells refs as "provider/model" references.
func refStrings(refs []modelrouter.Ref) []string {
	return slices.Collect(func(yield func(string) bool) {
		for _, r := range refs {
			if !yield(r.String()) {
				return
			}
		}
	})
}
