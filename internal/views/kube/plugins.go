// Package kube is the views context's Kubernetes adapter: Plugins reads the
// installed plugin instances (docs/DESIGN.md D-46, D-48) and how far each
// image is trusted (D-56) from the operator's Plugin resources, for the read
// API to list them and to mark transactions of removed instances (D-58).
//
// It reads the Plugin resource as unstructured data, only the fields it
// shows, so the views context doesn't depend on the plugins context's
// Kubernetes types; a test checks the field names against them. It only
// gets, lists and watches Plugins: the core has no right to change a plugin
// or a grant (D-46).
package kube

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/dynamic/dynamicinformer"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/tools/cache"

	"github.com/arkadiuss/openfief/internal/ingest"
	"github.com/arkadiuss/openfief/internal/views"
	"github.com/arkadiuss/openfief/internal/views/app"
)

// The operator's runtime contract (internal/plugins/operator): its
// condition types.
const (
	conditionReady     = "Ready"
	conditionSignature = "SignatureVerified"
)

// PluginResource returns the operator's Plugin custom resource.
func PluginResource() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: "openfief.io", Version: "v1alpha1", Resource: "plugins"}
}

// Plugins follows the Plugin resources of one namespace with an informer,
// so listing reads a cache that a watch keeps current. The core's
// ServiceAccount needs get, list and watch on plugins, which connector
// discovery already uses.
type Plugins struct {
	resource dynamic.ResourceInterface
	informer informers.GenericInformer
	factory  dynamicinformer.DynamicSharedInformerFactory
	started  atomic.Bool

	namespace string
}

// NewPlugins returns Plugins of namespace over the dynamic client dyn,
// relisting every resync.
func NewPlugins(dyn dynamic.Interface, namespace string, resync time.Duration) *Plugins {
	factory := dynamicinformer.NewFilteredDynamicSharedInformerFactory(dyn, resync, namespace, nil)
	return &Plugins{resource: dyn.Resource(PluginResource()).Namespace(namespace), informer: factory.ForResource(PluginResource()), factory: factory, namespace: namespace}
}

// Start starts the watch until ctx ends and waits until the cache has
// synced. Until then InstalledPlugins fails with app.ErrPluginsUnknown.
func (p *Plugins) Start(ctx context.Context) error {
	p.factory.Start(ctx.Done())
	if !cache.WaitForCacheSync(ctx.Done(), p.informer.Informer().HasSynced) {
		return fmt.Errorf("syncing the plugin cache: %w", context.Cause(ctx))
	}
	p.started.Store(true)
	return nil
}

// OnRemoved has fn called with the instance name of every Plugin resource
// that the watch sees deleted: the plugin is uninstalled (D-58), though Kubernetes may
// still be removing what the operator made for it. So is one that the watch finds replaced by another of the
// same name, whose deletion it missed: the cache then has the new one. A removal while the core was down is no
// event of a fresh process; the core's start sweeps what it left. Call it
// before Start; fn runs on the informer's goroutine, so it must not block
// for long.
func (p *Plugins) OnRemoved(fn func(instance string)) error {
	_, err := p.informer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		UpdateFunc: func(old, now any) {
			before, ok := old.(*unstructured.Unstructured)
			after, same := now.(*unstructured.Unstructured)
			if ok && same && before.GetUID() != after.GetUID() {
				fn(before.GetName())
			}
		},
		DeleteFunc: func(obj any) {
			if tomb, ok := obj.(cache.DeletedFinalStateUnknown); ok {
				obj = tomb.Obj
			}
			if u, ok := obj.(*unstructured.Unstructured); ok {
				fn(u.GetName())
			}
		},
	})
	if err != nil {
		return fmt.Errorf("watching for removed plugins: %w", err)
	}
	return nil
}

// InstalledPlugins returns every Plugin resource in the namespace, those
// being deleted included, or an error wrapping app.ErrPluginsUnknown before
// Start synced the cache.
func (p *Plugins) InstalledPlugins(context.Context) ([]views.PluginRecord, error) {
	if !p.started.Load() {
		return nil, fmt.Errorf("%w: the plugin cache has not synced", app.ErrPluginsUnknown)
	}
	objs, err := p.informer.Lister().List(labels.Everything())
	if err != nil {
		return nil, fmt.Errorf("listing plugins: %w", err)
	}
	out := make([]views.PluginRecord, 0, len(objs))
	for _, o := range objs {
		if u, ok := o.(*unstructured.Unstructured); ok {
			out = append(out, RecordOf(u))
		}
	}
	return out, nil
}

// liveWait is how long a read from the API server may take.
const liveWait = 10 * time.Second

// Live reads the Plugin resources from the API server, for whoever must not take an old state for
// a new one: a watch's cache may be behind another core's. A list that names no resourceVersion
// is the latest state.
type Live struct{ resource dynamic.ResourceInterface }

// Live returns p's resources as the API server has them. It needs no Start.
func (p *Plugins) Live() Live { return Live{p.resource} }

// InstalledPlugins returns every Plugin resource in the namespace, those being deleted included.
func (l Live) InstalledPlugins(ctx context.Context) ([]views.PluginRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, liveWait)
	defer cancel()
	list, err := l.resource.List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listing plugins at the API server: %w", err)
	}
	out := make([]views.PluginRecord, 0, len(list.Items))
	for i := range list.Items {
		out = append(out, RecordOf(&list.Items[i]))
	}
	return out, nil
}

// InstallUID returns the UID of the Plugin resource that is the instance's now, which
// another installed under its name doesn't share, and empty when there is none, it is being
// uninstalled, or nobody can tell before Start synced the cache.
func (p *Plugins) InstallUID(instance string) string {
	u := p.current(instance)
	if u == nil {
		return ""
	}
	return string(u.GetUID())
}

// InstallGrant returns what a caller proven to be the instance was accepted on: its install
// (InstallUID) with the capabilities and browser paths its grant approves now
// (status.effective), so that it differs once either moves. Empty as InstallUID is.
func (p *Plugins) InstallGrant(instance string) string {
	u := p.current(instance)
	if u == nil {
		return ""
	}
	return fmt.Sprintf("%s %q %q", u.GetUID(),
		nestedStrings(u, "status", "effective", "capabilities"), nestedStrings(u, "status", "effective", "browserPaths"))
}

// current returns the instance's Plugin resource from the watch's cache, and nil when there
// is none, it is being uninstalled, or Start hasn't synced the cache.
func (p *Plugins) current(instance string) *unstructured.Unstructured {
	if !p.started.Load() {
		return nil
	}
	o, err := p.informer.Lister().ByNamespace(p.namespace).Get(instance)
	u, ok := o.(*unstructured.Unstructured)
	if err != nil || !ok || u.GetDeletionTimestamp() != nil {
		return nil
	}
	return u
}

// RecordOf reads what the views show of a Plugin resource: its name and UID,
// spec.image, status.deployed.image, spec.manifest.capabilities, status.effective.capabilities,
// spec.manifest.marketData and status.effective.marketData (D-123),
// spec.manifest.institutions (D-182), the same of bondTerms and
// indexLevels (D-179) and of indexReadings (D-186), its
// Ready and SignatureVerified conditions, status.signature and
// status.untrustedSigners (D-169) and status.effective.browserPaths (D-81). A field
// that is missing or of another type reads as empty.
func RecordOf(u *unstructured.Unstructured) views.PluginRecord {
	r := views.PluginRecord{
		Instance:   u.GetName(),
		UID:        string(u.GetUID()),
		Deleting:   u.GetDeletionTimestamp() != nil,
		Generation: u.GetGeneration(),
		CreatedAt:  u.GetCreationTimestamp().UTC(),
		Image:      nestedString(u, "spec", "image"),
		Running:    nestedString(u, "status", "deployed", "image"),
		Requested:  nestedStrings(u, "spec", "manifest", "capabilities"),
		Effective:  nestedStrings(u, "status", "effective", "capabilities"),
		Trust:      nestedString(u, "status", "signature", "trust"),
		SignerKind: nestedString(u, "status", "signature", "signerKind"),
		Signer:     nestedString(u, "status", "signature", "signer"),

		UntrustedSigners: nestedStrings(u, "status", "untrustedSigners"),

		BrowserPath: firstOf(nestedStrings(u, "status", "effective", "browserPaths")),

		RequestsMarketData: nestedBool(u, "spec", "manifest", "marketData"),
		MarketData:         nestedBool(u, "status", "effective", "marketData"),

		RequestsFiefInstruments: nestedBool(u, "spec", "manifest", "fiefInstruments"),
		FiefInstruments:         nestedBool(u, "status", "effective", "fiefInstruments"),

		Institutions: institutions(u, "spec", "manifest", "institutions"),

		ApprovedInstitutions: institutions(u, "status", "effective", "institutions"),

		RequestsBondTerms:   nestedBool(u, "spec", "manifest", "bondTerms"),
		BondTerms:           nestedBool(u, "status", "effective", "bondTerms"),
		RequestsIndexLevels: nestedBool(u, "spec", "manifest", "indexLevels"),
		IndexLevels:         nestedBool(u, "status", "effective", "indexLevels"),

		RequestsIndexReadings: nestedBool(u, "spec", "manifest", "indexReadings"),
		IndexReadings:         nestedBool(u, "status", "effective", "indexReadings"),
	}
	conds, found, err := unstructured.NestedSlice(u.Object, "status", "conditions")
	if err != nil || !found {
		return r
	}
	for _, c := range conds {
		m, ok := c.(map[string]any)
		if !ok {
			continue
		}
		cond := views.Condition{Status: stringField(m, "status"), Reason: stringField(m, "reason")}
		switch m["type"] {
		case conditionReady:
			r.Ready = cond
		case conditionSignature:
			r.Signature = cond
		}
	}
	return r
}

// firstOf returns the first of xs, or "" when there is none.
func firstOf(xs []string) string {
	if len(xs) == 0 {
		return ""
	}
	return xs[0]
}

// nestedString returns the string at fields of u, or "" when there is
// none or it isn't a string.
func nestedString(u *unstructured.Unstructured, fields ...string) string {
	s, found, err := unstructured.NestedString(u.Object, fields...)
	if err != nil || !found {
		return ""
	}
	return s
}

// nestedBool returns the boolean at fields of u, or false when there is
// none or it isn't a boolean.
func nestedBool(u *unstructured.Unstructured, fields ...string) bool {
	b, found, err := unstructured.NestedBool(u.Object, fields...)
	return err == nil && found && b
}

// nestedStrings returns the strings at fields of u, or nil when there are
// none or they aren't all strings.
func nestedStrings(u *unstructured.Unstructured, fields ...string) []string {
	s, found, err := unstructured.NestedStringSlice(u.Object, fields...)
	if err != nil || !found {
		return nil
	}
	return s
}

// stringField returns m[key] when it is a string, and "" otherwise.
func stringField(m map[string]any, key string) string {
	s, ok := m[key].(string)
	if !ok {
		return ""
	}
	return s
}

// institutions reads the institutions at fields, each by the ID it has today
// (ingest.CurrentInstitution), which a plugin not yet upgraded doesn't use.
func institutions(u *unstructured.Unstructured, fields ...string) []string {
	out := nestedStrings(u, fields...)
	for i := range out {
		out[i] = string(ingest.CurrentInstitution(ingest.InstitutionID(out[i])))
	}
	return out
}
