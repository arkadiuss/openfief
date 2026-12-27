package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	fiefsapp "github.com/arkadiuss/openfief/internal/fiefs/app"
	"github.com/arkadiuss/openfief/internal/identity"
	ingestkube "github.com/arkadiuss/openfief/internal/ingest/kube"
	"github.com/arkadiuss/openfief/internal/orchestration/app/agenttools"
	orchestrationconnect "github.com/arkadiuss/openfief/internal/orchestration/connectapi"
	"github.com/arkadiuss/openfief/internal/plugins"
	pluginsapp "github.com/arkadiuss/openfief/internal/plugins/app"
	pluginskube "github.com/arkadiuss/openfief/internal/plugins/kube"
	"github.com/arkadiuss/openfief/internal/views"
	viewskube "github.com/arkadiuss/openfief/internal/views/kube"
)

// errInstallUnknown reports a caller whose plugin the watch doesn't show as the API server does
// yet, so that which install calls isn't known.
var errInstallUnknown = errors.New("which install of the plugin calls isn't known yet")

// agentCallers are who may call AgentToolsService: agent plugins, each known by its token as one
// install (D-307). Outside a cluster there are none: no build has another way around
// authentication (D-84).
type agentCallers struct {
	// reviewer accepts the token of any plugin that is installed; nil refuses every caller.
	reviewer pluginsapp.TokenReviewer
	// installed are the plugins as the watch has them.
	installed installedPlugins
}

var _ orchestrationconnect.Agents = agentCallers{}

// newAgentCallers returns the agents of the cluster cl, or none outside one.
func newAgentCallers(cl *cluster, installed *viewskube.Plugins, now func() time.Time, log *slog.Logger) (agentCallers, error) {
	if cl == nil || installed == nil {
		return agentCallers{}, nil
	}
	cached, err := cachedCallers(&installReviewer{viewReviewer: viewReviewer{
		next:    pluginskube.NewTokenReviewer(cl.client, plugins.CoreAudience),
		plugins: cl.dynamic.Resource(ingestkube.PluginResource()).Namespace(cl.namespace),
		log:     log,
	}, installUID: installed.InstallUID}, installed, now)
	if err != nil {
		return agentCallers{}, err
	}
	return agentCallers{reviewer: cached.reviewer, installed: installed}, nil
}

// VerifyAgent returns the install whose token it is. The plugin has to be there, not being
// uninstalled, and its running version has to have agent among what the owner granted. The
// owner's script tokens are no agent's, valid or not, which needs no look at any of them.
func (a agentCallers) VerifyAgent(ctx context.Context, token string) (agenttools.Caller, error) {
	if strings.HasPrefix(token, identity.SecretPrefix) {
		return agenttools.Caller{}, orchestrationconnect.ErrNotAnAgent
	}
	if a.reviewer == nil {
		return agenttools.Caller{}, fmt.Errorf("%w: not in a Kubernetes cluster", orchestrationconnect.ErrNotAuthenticated)
	}
	username, err := a.reviewer.ReviewToken(ctx, token)
	if errors.Is(err, pluginsapp.ErrUnauthenticated) {
		return agenttools.Caller{}, fmt.Errorf("%w: %w", orchestrationconnect.ErrNotAuthenticated, err)
	}
	if err != nil {
		return agenttools.Caller{}, fmt.Errorf("reviewing an agent's token: %w", err)
	}
	r, err := a.installOf(ctx, username, token)
	if err != nil {
		return agenttools.Caller{}, err
	}
	if !slices.Contains(r.Effective, string(plugins.CapabilityAgent)) {
		return agenttools.Caller{}, orchestrationconnect.ErrNotAnAgent
	}
	return agenttools.Caller{Agent: fiefsapp.AgentID(r.Instance), Install: r.UID}, nil
}

// installOf returns the plugin that is installed now, whose the token is.
func (a agentCallers) installOf(ctx context.Context, username, token string) (*views.PluginRecord, error) {
	name, known := plugins.PluginForServiceAccount(username)
	all, err := a.installed.InstalledPlugins(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the agent's plugin: %w", err)
	}
	at := slices.IndexFunc(all, func(r views.PluginRecord) bool { return known && r.Instance == name && !r.Deleting && r.UID != "" })
	// The plugin may have been replaced since the review: then the token is of the one before.
	if at < 0 || pluginsapp.IssuedBefore(token, all[at].CreatedAt) {
		return nil, fmt.Errorf("%w: its plugin isn't installed", orchestrationconnect.ErrNotAuthenticated)
	}
	return &all[at], nil
}

// installReviewer accepts the token of a plugin that is installed, whatever it may do. It refuses
// one from an earlier install, and can't tell while the watch and the API server disagree on which
// install there is.
type installReviewer struct {
	viewReviewer

	installUID func(instance string) string
}

// ReviewToken implements pluginsapp.TokenReviewer.
func (r *installReviewer) ReviewToken(ctx context.Context, token string) (string, error) {
	username, err := r.next.ReviewToken(ctx, token)
	if err != nil {
		return "", fmt.Errorf("reviewing: %w", err)
	}
	name, ok := plugins.PluginForServiceAccount(username)
	if !ok {
		return "", fmt.Errorf("%w: not a plugin", pluginsapp.ErrUnauthenticated)
	}
	u, err := r.plugins.Get(ctx, name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return "", fmt.Errorf("%w: plugin %s is not installed", pluginsapp.ErrUnauthenticated, name)
	}
	if err != nil {
		return "", fmt.Errorf("reading plugin %s: %w", name, err)
	}
	if u.GetDeletionTimestamp() != nil || r.ofAnEarlierInstall(ctx, token, u) {
		return "", fmt.Errorf("%w: plugin %s is being uninstalled, or the token is of an earlier install", pluginsapp.ErrUnauthenticated, name)
	}
	if string(u.GetUID()) != r.installUID(name) {
		return "", errInstallUnknown
	}
	return username, nil
}
