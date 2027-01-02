package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/arkadiuss/openfief/internal/plugins"
)

// Errors of the install use cases.
var (
	// ErrNoInstanceName reports an install with no instance name given and
	// none to derive from the catalog entry or the image (D-48).
	ErrNoInstanceName = errors.New("name the instance with --name")
	// ErrInstanceExists reports an install under a name that already has a
	// Plugin or a PluginGrant: an installed instance changes version only
	// through `openfief plugin upgrade` (D-47, D-90).
	ErrInstanceExists = errors.New("an instance of that name is already installed")
	// ErrNotInstalled reports an uninstall of a name with neither a Plugin
	// nor a PluginGrant.
	ErrNotInstalled = errors.New("no instance of that name is installed")
	// ErrNotTrusted reports an image the trust policy refuses: the operator
	// would never deploy it (D-57), so the CLI does not install it.
	ErrNotTrusted = errors.New("image refused by the trust policy")
	// ErrConfig reports a config the manifest's config schema rejects.
	ErrConfig = errors.New("config rejected")
	// ErrSettingMissing reports a setting the new version's config schema
	// requires that the config gives no value for.
	ErrSettingMissing = errors.New("a required setting has no value; give it in --config")
	// ErrSecretInUse reports an install or upgrade whose instance would
	// mount a Secret another installed instance already names: two
	// instances never share a Secret (D-89). Names join the instance and
	// the role with "--", which neither may hold, so two instances' roles
	// never spell one Secret; a grant can still name another instance's
	// Secret, and this check stays as a second layer (D-182).
	ErrSecretInUse = errors.New("another instance already names that Secret")
	// ErrSecretNotOwned reports a Secret an uninstall left alone because it
	// doesn't carry the instance's plugins.OwnerInstanceLabel (D-182).
	ErrSecretNotOwned = errors.New("the Secret is not labelled as this instance's")
	// ErrClusterService reports an in-cluster service the owner picked that
	// can't be reached as D-74 needs: no such port, or no pods selected.
	ErrClusterService = errors.New("in-cluster service unusable")
)

// ImageInspector reads an image from its registry: the trusted signatures
// over its digest that verify, and its signed manifest label. It is the same
// check the operator runs (D-56); cosign.Verifier implements it.
type ImageInspector interface {
	Inspect(ctx context.Context, image plugins.ImageRef) (plugins.SignedImage, error)
}

// Instance is one installed plugin instance as the cluster holds it: its
// Plugin, its PluginGrant, or both.
type Instance struct {
	Name string
	// Image is the Plugin's image; empty without a Plugin.
	Image string
	// HasPlugin and HasGrant say which resources exist.
	HasPlugin, HasGrant bool
	// Secrets are the Secret names its manifest or its grant names.
	Secrets []string
	// SecretOwners maps each of Secrets that exists to the instance its
	// plugins.OwnerInstanceLabel names, empty when it has none (D-182).
	SecretOwners map[string]string
	// Signature is the reason of the Plugin's SignatureVerified condition,
	// such as Verified or SignedByTrustedSigner, and for an image refused
	// as signed by untrusted signers those signers in parentheses (D-169);
	// empty before the operator checked it.
	Signature string
	// Ready is the status of its Ready condition, with the reason when it is
	// not True, such as "False (NoGrant)"; empty before the operator saw it.
	Ready string
	// UpToDate is the status of its UpToDate condition, written as Ready is:
	// Unknown before the operator answered about the Plugin as it is now.
	UpToDate string
	// Pending reports permissions waiting for the owner's approval.
	Pending bool
	// ClusterService is the in-cluster service the Plugin names (D-74);
	// nil when it names none.
	ClusterService *plugins.ClusterService
	// BrowserPath is the browser path the Plugin's manifest declares
	// (D-81); empty when it declares none.
	BrowserPath string
	// Institutions are the institutions the Plugin's manifest declares it
	// books for (D-182, D-185).
	Institutions []string
}

// SharedInstitutions returns the institutions p books for that another
// installed instance already books for, with that instance (D-185): the
// install shows each as a warning, and so does an upgrade that changes the
// institutions.
func SharedInstitutions(ctx context.Context, store InstanceStore, p *plugins.Plugin) ([]plugins.SharedInstitution, error) {
	if len(p.Manifest.Institutions) == 0 {
		return nil, nil
	}
	all, err := store.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list instances: %w", err)
	}
	holders := make([]plugins.InstitutionHolder, 0, len(all))
	for i := range all {
		holders = append(holders, plugins.InstitutionHolder{Instance: all[i].Name, Institutions: all[i].Institutions})
	}
	return plugins.SharedInstitutions(p.Name, p.Manifest.Institutions, holders), nil
}

// CheckBrowserView refuses p, about to be installed or to replace its
// instance's version, when it declares a browser path while another
// installed instance declares one: at most one instance holds a browser
// path (D-114). The error wraps plugins.ErrBrowserPathHeld.
func CheckBrowserView(ctx context.Context, store InstanceStore, p *plugins.Plugin) error {
	if p.Manifest.BrowserPath == "" {
		return nil
	}
	all, err := store.List(ctx)
	if err != nil {
		return fmt.Errorf("list instances: %w", err)
	}
	return checkBrowserView(all, p)
}

// CheckSecrets refuses the version p of an instance, with its grant g,
// about to be installed or to replace the instance's version, when another
// installed instance names a Secret g names (D-89, D-182). The error wraps
// ErrSecretInUse.
func CheckSecrets(ctx context.Context, store InstanceStore, p *plugins.Plugin, g *plugins.Grant) error {
	if len(g.Permissions.Secrets) == 0 {
		return nil
	}
	all, err := store.List(ctx)
	if err != nil {
		return fmt.Errorf("list instances: %w", err)
	}
	return checkSecrets(all, p.Name, g.Permissions.Secrets)
}

// checkSecrets refuses secrets, the Secrets instance would name, when an
// installed instance in all other than instance names one of them.
func checkSecrets(all []Instance, instance string, secrets []string) error {
	for i := range all {
		if all[i].Name == instance {
			continue
		}
		for _, s := range secrets {
			if slices.Contains(all[i].Secrets, s) {
				return fmt.Errorf("%w: %s, named by %s", ErrSecretInUse, s, all[i].Name)
			}
		}
	}
	return nil
}

// checkBrowserView is CheckBrowserView over the installed instances all.
func checkBrowserView(all []Instance, p *plugins.Plugin) error {
	var held []plugins.BrowserView
	for i := range all {
		if all[i].BrowserPath != "" {
			held = append(held, plugins.BrowserView{Instance: all[i].Name, Path: all[i].BrowserPath})
		}
	}
	if err := plugins.RefuseSecondBrowserView(p.Name, p.Manifest.BrowserPath, held); err != nil {
		return fmt.Errorf("%s declares browser path %s: %w", p.Name, p.Manifest.BrowserPath, err)
	}
	return nil
}

// ClusterServiceInfo is what the CLI reads about an in-cluster service the
// owner picked (D-74), with the owner's kubeconfig: the pod port behind the
// Service port, as written (a number or a port name), the Service's pod
// selector, and whether its namespace has NetworkPolicies of its own, in
// which case the owner must add an ingress rule there.
type ClusterServiceInfo struct {
	TargetPort                  string
	Selector                    map[string]string
	NamespaceHasNetworkPolicies bool
}

// InstanceStore holds the installed instances: in a cluster, the Plugin and
// PluginGrant resources and the owner's Secrets, written with the owner's
// own kubeconfig (D-46).
type InstanceStore interface {
	// List returns every installed instance, sorted by name.
	List(ctx context.Context) ([]Instance, error)
	// Create applies a new instance's Plugin and grant. It fails with
	// ErrInstanceExists when either already exists.
	Create(ctx context.Context, p *plugins.Plugin, g *plugins.Grant) error
	// Get reads an installed instance's Plugin and grant. It fails with
	// ErrNotInstalled when either is missing.
	Get(ctx context.Context, name string) (plugins.Plugin, plugins.Grant, error)
	// Update replaces an installed instance's Plugin and grant, for a
	// confirmed upgrade (D-90). It fails with ErrNotInstalled when either is
	// missing.
	Update(ctx context.Context, p *plugins.Plugin, g *plugins.Grant) error
	// Delete removes an instance's grant, its Plugin and the named Secrets;
	// one already gone is not an error. A named Secret that doesn't carry
	// the instance's plugins.OwnerInstanceLabel when it is deleted is left
	// alone, and Delete reports it (D-182).
	Delete(ctx context.Context, name string, secrets []string) error
}

// InstallRequest is what the owner asked to install: the argument (a
// catalog name or an image reference), the instance name, which may be
// empty, the config, a JSON document or nothing, and the in-cluster service
// the owner picked for a manifest that asks for one (D-74), or nil, and
// whether the owner expects an extra CA bundle for the instance.
type InstallRequest struct {
	Arg string
	// Version picks the catalog entry of that version when Arg is a catalog
	// name (D-90); empty resolves Arg alone.
	Version        string
	Name           string
	Config         []byte
	ClusterService *plugins.ClusterService
	ExtraCA        bool
}

// Proposal is an install ready for the owner's confirmation: what will be
// applied, and why the image is trusted.
type Proposal struct {
	Plugin   plugins.Plugin
	Grant    plugins.Grant
	Decision plugins.TrustDecision
	// Entry is the catalog entry that pins the image; nil when unverified.
	Entry *plugins.CatalogEntry
	// ConfigHosts are the egress hosts the config gives, by field (D-75).
	ConfigHosts []plugins.ConfigHost
	// Shared are the institutions it books for that another installed
	// instance already books for (D-185), set by the CLI before it asks.
	Shared []plugins.SharedInstitution
}

// PickClusterService sets the in-cluster service the owner picked after the
// proposal was prepared (D-74): the Plugin requests it and the grant
// approves exactly what the Plugin now requests.
func (p *Proposal) PickClusterService(cs plugins.ClusterService) error {
	plugin := p.Plugin
	plugin.ClusterService = &cs
	if err := plugin.Validate(); err != nil {
		return fmt.Errorf("in-cluster service: %w", err)
	}
	p.Plugin = plugin
	p.Grant.Permissions = plugin.Requested()
	return nil
}

// Installer prepares installs: it resolves the argument against the
// catalog, verifies the image with the same trust policy as the operator
// (D-45, D-56) and checks the config against the manifest's schema.
type Installer struct {
	Images  ImageInspector
	Policy  *plugins.TrustPolicy
	Catalog *plugins.Catalog
	// ValidateConfig checks a config against a JSON Schema; nil checks
	// nothing beyond the config being JSON.
	ValidateConfig func(schema, config []byte) error
}

// Prepare resolves, verifies and plans an install without changing
// anything. An image the trust policy refuses fails with ErrNotTrusted.
func (in *Installer) Prepare(ctx context.Context, req *InstallRequest) (Proposal, error) {
	src, err := plugins.ResolveInstallSource(in.Catalog, req.Arg)
	if req.Version != "" {
		src, err = plugins.ResolveInstallVersion(in.Catalog, req.Arg, req.Version)
	}
	if err != nil {
		return Proposal{}, fmt.Errorf("resolve %q: %w", req.Arg, err)
	}
	name := req.Name
	if name == "" {
		if name = plugins.DefaultInstanceName(&src); name == "" {
			return Proposal{}, fmt.Errorf("%w: %s", ErrNoInstanceName, src.Image)
		}
	}
	signed, decision, err := in.verify(ctx, src.Image, req.Config)
	if err != nil {
		return Proposal{}, err
	}
	p, g, err := plugins.PlanInstall(name, &signed, req.Config, req.ClusterService)
	if err != nil {
		return Proposal{}, fmt.Errorf("plan install: %w", err)
	}
	if err := p.SetExtraCA(req.ExtraCA); err != nil {
		return Proposal{}, fmt.Errorf("plan install: %w", err)
	}
	out := Proposal{Plugin: p, Grant: g, Decision: decision, ConfigHosts: configHosts(&p)}
	if decision.Trust == plugins.Verified {
		out.Entry = src.Entry
	}
	return out, nil
}

// verify reads an image's signatures and signed manifest label, lets the
// trust policy decide (D-56) and checks config against the manifest's
// schema.
func (in *Installer) verify(ctx context.Context, image plugins.ImageRef, config []byte) (plugins.SignedImage, plugins.TrustDecision, error) {
	signed, err := in.Images.Inspect(ctx, image)
	if err != nil {
		return plugins.SignedImage{}, plugins.TrustDecision{}, fmt.Errorf("check image %s: %w", image, err)
	}
	decision, err := in.Policy.Decide(&signed, nil)
	if err != nil {
		return plugins.SignedImage{}, plugins.TrustDecision{}, fmt.Errorf("%w: %w", ErrNotTrusted, err)
	}
	if err := in.checkConfig(signed.Manifest.ConfigSchema, config); err != nil {
		return plugins.SignedImage{}, plugins.TrustDecision{}, err
	}
	return signed, decision, nil
}

// checkConfig checks config against schema, naming any required setting it
// lacks. What the schema rejects isn't quoted when the config holds a value
// the schema marks as secret.
func (in *Installer) checkConfig(schema, config []byte) error {
	if missing := plugins.MissingSettings(schema, config); len(missing) > 0 {
		return fmt.Errorf("%w: %w: %s", ErrConfig, ErrSettingMissing, strings.Join(missing, ", "))
	}
	if in.ValidateConfig == nil {
		return nil
	}
	err := in.ValidateConfig(schema, config)
	if err == nil {
		return nil
	}
	secrecy := plugins.SecretSettings(schema)
	if len(secrecy.Found(config)) > 0 {
		return fmt.Errorf("%w: the details are withheld, since the config holds a setting its schema marks as secret", ErrConfig)
	}
	return fmt.Errorf("%w: %w", ErrConfig, err)
}

// configHosts lists the hosts p's config gives (D-75); none for a config
// Validate refuses, which never gets this far.
func configHosts(p *plugins.Plugin) []plugins.ConfigHost {
	hosts, err := plugins.ConfigHosts(&p.Manifest, p.Config)
	if err != nil {
		return nil
	}
	return hosts
}

// Install applies a confirmed proposal. It refuses one whose Secrets another
// installed instance already names (D-89), and one that declares a browser
// path while another instance declares one (D-114).
func Install(ctx context.Context, store InstanceStore, p *Proposal) error {
	all, err := store.List(ctx)
	if err != nil {
		return fmt.Errorf("install %q: list instances: %w", p.Plugin.Name, err)
	}
	if err := checkBrowserView(all, &p.Plugin); err != nil {
		return fmt.Errorf("install %q: %w", p.Plugin.Name, err)
	}
	// The instance itself is skipped: Create refuses it with ErrInstanceExists.
	if err := checkSecrets(all, p.Plugin.Name, p.Grant.Permissions.Secrets); err != nil {
		return fmt.Errorf("install %q: %w", p.Plugin.Name, err)
	}
	if err := store.Create(ctx, &p.Plugin, &p.Grant); err != nil {
		return fmt.Errorf("install %q: %w", p.Plugin.Name, err)
	}
	return nil
}

// UninstallPlan is what uninstalling an instance removes (D-58): its
// PluginGrant and its Plugin, whose owned workload the cluster's garbage
// collector deletes and whose allow-list entry the operator drops, and the
// Secrets labelled as the instance's that no other instance names (D-182).
// Data the instance brought into the ledger is never touched.
type UninstallPlan struct {
	Instance Instance
	Secrets  plugins.UninstallSecrets
}

// PlanUninstall finds the instance and the Secrets its uninstall deletes,
// without changing anything.
func PlanUninstall(ctx context.Context, store InstanceStore, name string) (UninstallPlan, error) {
	all, err := store.List(ctx)
	if err != nil {
		return UninstallPlan{}, fmt.Errorf("list instances: %w", err)
	}
	i := slices.IndexFunc(all, func(in Instance) bool { return in.Name == name })
	if i < 0 {
		return UninstallPlan{}, fmt.Errorf("%w: %q", ErrNotInstalled, name)
	}
	var others []string
	for j := range all {
		if j != i {
			others = append(others, all[j].Secrets...)
		}
	}
	return UninstallPlan{Instance: all[i], Secrets: plugins.SecretsToDelete(name, all[i].Secrets, others, all[i].SecretOwners)}, nil
}

// Uninstall carries out a confirmed plan.
func Uninstall(ctx context.Context, store InstanceStore, plan *UninstallPlan) error {
	if err := store.Delete(ctx, plan.Instance.Name, plan.Secrets.Delete); err != nil {
		return fmt.Errorf("uninstall %q: %w", plan.Instance.Name, err)
	}
	return nil
}

// Instances lists the installed instances, sorted by name.
func Instances(ctx context.Context, store InstanceStore) ([]Instance, error) {
	all, err := store.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list instances: %w", err)
	}
	slices.SortFunc(all, func(a, b Instance) int { return strings.Compare(a.Name, b.Name) })
	return all, nil
}
