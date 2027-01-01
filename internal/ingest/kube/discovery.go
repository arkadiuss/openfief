// Package kube is the ingest context's Kubernetes adapter: Discovery finds
// the connector instances that run in the cluster (docs/DESIGN.md D-48,
// D-49) and the address of each one's Service, by watching the operator's
// Plugin resources and the Services it creates for them.
//
// It reads the Plugin resource as unstructured data, only the fields it
// needs, so the ingest context doesn't depend on the plugins context's
// Kubernetes types. The names it relies on are the operator's runtime
// contract: the plugin label, the app name label and the connect port.
package kube

import (
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/dynamic/dynamicinformer"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/cache"

	"github.com/arkadiuss/openfief/internal/ingest"
)

// The operator's runtime contract (internal/plugins/operator).
const (
	// LabelPlugin names the plugin an object belongs to.
	LabelPlugin = "openfief.io/plugin"
	// LabelName and PluginAppName mark every object of every plugin.
	LabelName     = "app.kubernetes.io/name"
	PluginAppName = "openfief-plugin"
	// PortName names the Connect RPC port of a plugin's Service.
	PortName = "connect"
	// CapabilityConnector is the capability of a connector plugin.
	CapabilityConnector = "connector"
	// CapabilityModelProvider is the capability of a model-provider plugin
	// (D-205).
	CapabilityModelProvider = "model-provider"
)

// PluginResource returns the operator's Plugin custom resource.
func PluginResource() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: "openfief.io", Version: "v1alpha1", Resource: "plugins"}
}

// Discovery errors.
var (
	// ErrNotStarted reports a Discovery used before Start synced it.
	ErrNotStarted = errors.New("connector discovery not started")
	// ErrNoAddress reports an instance without a Service the core can call.
	ErrNoAddress = errors.New("connector instance has no address")
	// ErrNoSuchInstance reports a name no Plugin resource has.
	ErrNoSuchInstance = errors.New("no such plugin instance")
	// ErrNotModelProvider reports a plugin instance whose effective
	// capabilities do not include model-provider: a connector, a view, or a
	// model provider whose grant does not approve the capability.
	ErrNotModelProvider = errors.New("not a model-provider instance")
	// ErrNotRunning reports a model-provider instance that is not running
	// now: being deleted, not Ready, or not yet reconciled. It is transient,
	// not a mistake of the one who named it.
	ErrNotRunning = errors.New("model-provider instance not running")
)

// Discovery follows the cluster's Plugin resources and plugin Services in
// one namespace with informers, so listing reads a cache that watches keep
// current. The core's ServiceAccount needs get, list and watch on both.
type Discovery struct {
	plugins  informers.GenericInformer
	services cache.SharedIndexInformer
	factory  dynamicinformer.DynamicSharedInformerFactory
	core     informers.SharedInformerFactory
	ns       string
	started  bool
}

// NewDiscovery returns a Discovery of namespace over the dynamic client dyn
// and client, which relists every resync.
func NewDiscovery(dyn dynamic.Interface, client kubernetes.Interface, namespace string, resync time.Duration) *Discovery {
	factory := dynamicinformer.NewFilteredDynamicSharedInformerFactory(dyn, resync, namespace, nil)
	core := informers.NewSharedInformerFactoryWithOptions(client, resync, informers.WithNamespace(namespace),
		informers.WithTweakListOptions(func(o *metav1.ListOptions) { o.LabelSelector = LabelName + "=" + PluginAppName }))
	return &Discovery{
		plugins:  factory.ForResource(PluginResource()),
		services: core.Core().V1().Services().Informer(),
		factory:  factory,
		core:     core,
		ns:       namespace,
	}
}

// Start starts the watches until ctx ends and waits until the caches have
// synced.
func (d *Discovery) Start(ctx context.Context) error {
	d.factory.Start(ctx.Done())
	d.core.Start(ctx.Done())
	if !cache.WaitForCacheSync(ctx.Done(), d.plugins.Informer().HasSynced, d.services.HasSynced) {
		return fmt.Errorf("syncing the plugin caches: %w", context.Cause(ctx))
	}
	d.started = true
	return nil
}

// ConnectorInstances returns the names of the connector instances that run
// now, in name order: Plugins whose running version may act as a connector
// and that are Ready, with a Service the core can call.
func (d *Discovery) ConnectorInstances(context.Context) ([]string, error) {
	if !d.started {
		return nil, ErrNotStarted
	}
	objs, err := d.plugins.Lister().List(labels.Everything())
	if err != nil {
		return nil, fmt.Errorf("listing plugins: %w", err)
	}
	var names []string
	for _, o := range objs {
		u, ok := o.(*unstructured.Unstructured)
		if !ok || !RunningConnector(u) {
			continue
		}
		if _, err := d.BaseURL(u.GetName()); err == nil {
			names = append(names, u.GetName())
		}
	}
	slices.Sort(names)
	return names, nil
}

// ModelProviderInstances returns the names of the model-provider instances
// that run now, in name order: Plugins whose running version may act as a
// model provider and that are Ready, with a Service the core can call.
func (d *Discovery) ModelProviderInstances(context.Context) ([]string, error) {
	if !d.started {
		return nil, ErrNotStarted
	}
	objs, err := d.plugins.Lister().List(labels.Everything())
	if err != nil {
		return nil, fmt.Errorf("listing plugins: %w", err)
	}
	var names []string
	for _, o := range objs {
		u, ok := o.(*unstructured.Unstructured)
		if !ok || !runningAs(u, CapabilityModelProvider) {
			continue
		}
		if _, err := d.BaseURL(u.GetName()); err == nil {
			names = append(names, u.GetName())
		}
	}
	slices.Sort(names)
	return names, nil
}

// Declarations returns what the running version of instance declares in
// its manifest (D-112, D-109, D-123): its Plugin resource's
// status.deployed.manifest, the version the operator verified and runs, or
// that of the one before while another image starts,
// and status.effective for what the grant approves of it.
// An instance with no such resource, or nothing running, declares nothing.
func (d *Discovery) Declarations(_ context.Context, instance string) (ingest.Declarations, error) {
	if !d.started {
		return ingest.Declarations{}, ErrNotStarted
	}
	o, err := d.plugins.Lister().ByNamespace(d.ns).Get(instance)
	if err != nil {
		if apierrors.IsNotFound(err) {
			return ingest.Declarations{}, nil
		}
		return ingest.Declarations{}, fmt.Errorf("plugin %s: %w", instance, err)
	}
	u, ok := o.(*unstructured.Unstructured)
	if !ok {
		return ingest.Declarations{}, nil
	}
	return DeployedDeclarations(u), nil
}

// DeployedDeclarations reads the declarations of a Plugin resource's
// running version from status.deployed.manifest, the institutions it books
// for from status.effective.institutions, those its signed manifest
// declares and its PluginGrant approves (D-182, D-185), and whether it is a market-data connector from
// status.effective.marketData, which is true only when the manifest
// declares it and the PluginGrant approves it (D-123), whether it is told what
// fiefs may trade from status.effective.fiefInstruments, and so whether it
// may deliver bond terms and index levels from status.effective.bondTerms
// and indexLevels (D-179), and index readings from
// status.effective.indexReadings (D-186); a field that is missing or of another type
// declares nothing. Of a market-data connector it also reads where the running
// image comes from.
//
// While another image starts, status.deployed is empty and status.effective stays. The
// manifest is then that of status.lastDeployed, so that a delivery the old version sent isn't
// taken for one of a connector that declares nothing. Runs stays false, since nothing does.
func DeployedDeclarations(u *unstructured.Unstructured) ingest.Declarations {
	flag := func(fields ...string) bool {
		v, found, err := unstructured.NestedBool(u.Object, append([]string{"status"}, fields...)...)
		return found && err == nil && v
	}
	version := declaring(u)
	d := ingest.Declarations{
		Runs:             textOf(u, "status", "deployed", "image") != "",
		CrossCheckPrices: flag(version, "manifest", "crossCheckPrices"),
		StatementFiles:   flag(version, "manifest", "statementFiles"),
		MarketData:       flag("effective", "marketData"),
		FiefInstruments:  flag("effective", "fiefInstruments"),
		BondTerms:        flag("effective", "bondTerms"),
		IndexLevels:      flag("effective", "indexLevels"),
		IndexReadings:    flag("effective", "indexReadings"),
	}
	institutions, _, err := unstructured.NestedStringSlice(u.Object, "status", "effective", "institutions")
	if err == nil {
		for _, in := range institutions {
			d.Institutions = append(d.Institutions, ingest.CurrentInstitution(ingest.InstitutionID(in)))
		}
	}
	if d.MarketData {
		d.Repository, d.Signer = deployedRepository(u), deployedSigner(u)
	}
	return d
}

// declaring returns the field of a Plugin resource's status that has the version whose manifest
// counts: lastDeployed while another image starts, and else deployed. Without status.effective
// nothing runs or starts, so what ran last says nothing.
func declaring(u *unstructured.Unstructured) string {
	has := func(field string) bool {
		_, found, err := unstructured.NestedMap(u.Object, "status", field)
		return found && err == nil
	}
	if !has("deployed") && has("effective") {
		return "lastDeployed"
	}
	return "deployed"
}

// deployedRepository returns the repository of a Plugin resource's running image,
// status.deployed.image without its tag and digest.
func deployedRepository(u *unstructured.Unstructured) string {
	repository, _, _ := strings.Cut(textOf(u, "status", "deployed", "image"), "@")
	if tag := strings.LastIndex(repository, ":"); tag > strings.LastIndex(repository, "/") {
		return repository[:tag]
	}
	return repository
}

// deployedSigner returns who signed a Plugin resource's running image: the kind and name of
// status.signature, which is of spec.image, so empty unless that is the image that runs.
func deployedSigner(u *unstructured.Unstructured) string {
	name := textOf(u, "status", "signature", "signer")
	if name == "" || textOf(u, "status", "deployed", "image") != textOf(u, "spec", "image") {
		return ""
	}
	return textOf(u, "status", "signature", "signerKind") + "/" + name
}

// textOf returns u's text at fields, empty when there is none.
func textOf(u *unstructured.Unstructured, fields ...string) string {
	v, _, err := unstructured.NestedString(u.Object, fields...)
	if err != nil {
		return ""
	}
	return v
}

// BaseURL returns the URL the core calls instance at: http:// and its
// Service's ClusterIP and connect port, so no DNS lookup is needed.
func (d *Discovery) BaseURL(instance string) (string, error) {
	for _, o := range d.services.GetStore().List() {
		svc, ok := o.(*corev1.Service)
		if !ok || svc.Labels[LabelPlugin] != instance {
			continue
		}
		if addr, ok := ServiceAddress(svc); ok {
			return "http://" + addr, nil
		}
	}
	return "", fmt.Errorf("%w: %s", ErrNoAddress, instance)
}

// ModelProviderBaseURL returns the URL the core calls the model-provider
// instance at, as BaseURL does, but only while the instance runs and may act
// as a model provider (D-205): a route naming any other plugin sends nothing
// to it. It tells apart a name no plugin has (ErrNoSuchInstance), a plugin
// that is no model provider (ErrNotModelProvider, which a broken route
// raises an attention item for, D-196) and a model provider that does not
// run now (ErrNotRunning, which only falls through to the route's next model).
func (d *Discovery) ModelProviderBaseURL(instance string) (string, error) {
	if !d.started {
		return "", ErrNotStarted
	}
	o, err := d.plugins.Lister().ByNamespace(d.ns).Get(instance)
	if err != nil {
		return "", fmt.Errorf("%w: %s: %w", ErrNoSuchInstance, instance, err)
	}
	u, ok := o.(*unstructured.Unstructured)
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrNotRunning, instance)
	}
	// Capabilities that are not reported yet leave the plugin unreconciled.
	caps, found, err := unstructured.NestedStringSlice(u.Object, "status", "effective", "capabilities")
	switch {
	case err != nil || !found:
		return "", fmt.Errorf("%w: %s", ErrNotRunning, instance)
	case !slices.Contains(caps, CapabilityModelProvider):
		return "", fmt.Errorf("%w: %s", ErrNotModelProvider, instance)
	case !runningAs(u, CapabilityModelProvider):
		return "", fmt.Errorf("%w: %s", ErrNotRunning, instance)
	}
	return d.BaseURL(instance)
}

// RunningConnector reports whether a Plugin resource runs a version that
// may act as a connector: not being deleted, its Ready condition True, and
// connector among its effective capabilities.
func RunningConnector(u *unstructured.Unstructured) bool {
	return runningAs(u, CapabilityConnector)
}

// runningAs reports whether a Plugin resource runs a version that may act
// as capability: not being deleted, Ready, with capability among its
// effective capabilities.
func runningAs(u *unstructured.Unstructured, capability string) bool {
	if u.GetDeletionTimestamp() != nil {
		return false
	}
	caps, _, err := unstructured.NestedStringSlice(u.Object, "status", "effective", "capabilities")
	if err != nil || !slices.Contains(caps, capability) {
		return false
	}
	conds, _, err := unstructured.NestedSlice(u.Object, "status", "conditions")
	if err != nil {
		return false
	}
	for _, c := range conds {
		m, ok := c.(map[string]any)
		if ok && m["type"] == "Ready" && m["status"] == string(metav1.ConditionTrue) {
			return true
		}
	}
	return false
}

// ServiceAddress returns a plugin Service's "ClusterIP:port" for its connect
// port, or false when it has no ClusterIP or no such port.
func ServiceAddress(svc *corev1.Service) (string, bool) {
	ip := svc.Spec.ClusterIP
	if ip == "" || ip == corev1.ClusterIPNone {
		return "", false
	}
	for _, p := range svc.Spec.Ports {
		if p.Name == PortName && p.Port > 0 {
			return net.JoinHostPort(ip, strconv.Itoa(int(p.Port))), true
		}
	}
	return "", false
}
