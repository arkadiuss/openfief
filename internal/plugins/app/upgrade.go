package app

import (
	"context"
	"fmt"

	"github.com/arkadiuss/openfief/internal/plugins"
)

// UpgradeRequest is what the owner asked to upgrade (D-90): the instance,
// the version (a catalog version or a digest-pinned image reference) and a
// new config, or nil to keep the instance's, and whether the instance
// expects an extra CA bundle from now on, or nil to keep that while the new
// manifest still asks for its Secret role.
type UpgradeRequest struct {
	Instance string
	Version  string
	Config   []byte
	ExtraCA  *bool
}

// UpgradeProposal is an upgrade ready for the owner's confirmation: the new
// version as a Proposal, the version it replaces, and how the permissions
// they request differ.
type UpgradeProposal struct {
	Proposal

	// From is the installed version.
	From plugins.Plugin
	// Diff is what the new version requests beyond the installed one, and
	// what it no longer requests.
	Diff plugins.PermissionsDiff
	// Regranted is what the new grant approves that the installed grant
	// doesn't, beyond Diff.Added: such as a permission the owner took away.
	Regranted plugins.Permissions
	// Settings is how the config schemas of the two versions' signed
	// manifests differ (D-308).
	Settings plugins.SettingsDiff
	// SettingsUnknown says why the installed version's settings couldn't be
	// read, and Settings then compares nothing; nil when they could.
	SettingsUnknown error
	// Secrecy is which settings either version marks as secret.
	Secrecy plugins.Secrecy
}

// PrepareUpgrade resolves the version against the catalog and the
// instance's current image, verifies the new image with the operator's
// trust policy (D-56) and checks the config, without changing anything.
// --extra-ca on a new version whose manifest doesn't ask for the CA bundle
// role fails with plugins.ErrExtraCANotRequested.
// An instance that isn't installed fails with ErrNotInstalled, and a
// version that would name another instance's Secret with ErrSecretInUse.
func (in *Installer) PrepareUpgrade(ctx context.Context, store InstanceStore, req UpgradeRequest) (UpgradeProposal, error) {
	current, granted, err := store.Get(ctx, req.Instance)
	if err != nil {
		return UpgradeProposal{}, fmt.Errorf("upgrade %q: %w", req.Instance, err)
	}
	image, err := plugins.ParseImageRef(current.Image)
	if err != nil {
		return UpgradeProposal{}, fmt.Errorf("upgrade %q: installed image: %w", req.Instance, err)
	}
	src, err := plugins.ResolveUpgradeSource(in.Catalog, image, req.Version)
	if err != nil {
		return UpgradeProposal{}, fmt.Errorf("resolve %q: %w", req.Version, err)
	}
	config := req.Config
	if config == nil {
		config = current.Config
	}
	signed, decision, err := in.verify(ctx, src.Image, config)
	if err != nil {
		return UpgradeProposal{}, err
	}
	p, g, err := planUpgrade(&current, &signed, config, req.ExtraCA)
	if err != nil {
		return UpgradeProposal{}, fmt.Errorf("plan upgrade: %w", err)
	}
	if checkErr := checkUpgrade(ctx, store, &p, &g); checkErr != nil {
		return UpgradeProposal{}, fmt.Errorf("upgrade %q: %w", req.Instance, checkErr)
	}
	from, to := current.Requested(), p.Requested()
	out := UpgradeProposal{
		Proposal: Proposal{Plugin: p, Grant: g, Decision: decision, ConfigHosts: configHosts(&p)},
		From:     current,
		Diff:     plugins.DiffPermissions(&from, &to),
	}
	if decision.Trust == plugins.Verified {
		out.Entry = src.Entry
	}
	in.compare(ctx, &out, image, &granted)
	if out.Shared, err = upgradeShared(ctx, store, &out); err != nil {
		return UpgradeProposal{}, fmt.Errorf("upgrade %q: %w", req.Instance, err)
	}
	return out, nil
}

// compare sets on out what the new version changes against the installed
// one beyond its requested permissions: what its grant approves that granted
// doesn't, its settings, read from the signed manifest of image, the
// installed version's, and which of them are secret (D-308).
func (in *Installer) compare(ctx context.Context, out *UpgradeProposal, image plugins.ImageRef, granted *plugins.Grant) {
	held, to := granted.Permissions, out.Plugin.Requested()
	again := plugins.DiffPermissions(&held, &to).Added
	out.Regranted = plugins.DiffPermissions(&out.Diff.Added, &again).Added
	schema, unknown := in.signedSchema(ctx, image)
	out.SettingsUnknown = unknown
	if unknown == nil {
		out.Settings = plugins.DiffSettings(schema, out.Plugin.Manifest.ConfigSchema)
	}
	// The Plugin's own copy is read only for its marks, which hide values.
	out.Secrecy = plugins.SecretSettings(schema, out.From.Manifest.ConfigSchema, out.Plugin.Manifest.ConfigSchema)
}

// signedSchema reads the config schema of the signed manifest of image, the
// installed version's, which the Plugin may not repeat (D-308).
func (in *Installer) signedSchema(ctx context.Context, image plugins.ImageRef) ([]byte, error) {
	signed, err := in.Images.Inspect(ctx, image)
	if err != nil {
		return nil, fmt.Errorf("check image %s: %w", image, err)
	}
	if _, err := in.Policy.Decide(&signed, nil); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNotTrusted, err)
	}
	return signed.Manifest.ConfigSchema, nil
}

// planUpgrade plans the upgrade of current to signed with config and,
// unless extraCA is nil, sets whether the instance expects an extra CA
// bundle from now on.
func planUpgrade(current *plugins.Plugin, signed *plugins.SignedImage, config []byte, extraCA *bool) (plugins.Plugin, plugins.Grant, error) {
	p, g, err := plugins.PlanUpgrade(current, signed, config)
	if err != nil {
		return plugins.Plugin{}, plugins.Grant{}, fmt.Errorf("plan: %w", err)
	}
	if extraCA != nil {
		if setErr := p.SetExtraCA(*extraCA); setErr != nil {
			return plugins.Plugin{}, plugins.Grant{}, fmt.Errorf("extra CA: %w", setErr)
		}
	}
	return p, g, nil
}

// checkUpgrade refuses the version p, with its grant g, when it declares a
// browser path while another instance declares one (D-114) or names a
// Secret another instance names (D-89, D-182).
func checkUpgrade(ctx context.Context, store InstanceStore, p *plugins.Plugin, g *plugins.Grant) error {
	if err := CheckBrowserView(ctx, store, p); err != nil {
		return err
	}
	return CheckSecrets(ctx, store, p, g)
}

// upgradeShared returns, for an upgrade that changes the institutions, those
// of them another instance already books for, which it warns about as an
// install does (D-90, D-185); nothing for one that doesn't change them.
func upgradeShared(ctx context.Context, store InstanceStore, up *UpgradeProposal) ([]plugins.SharedInstitution, error) {
	if len(up.Diff.Added.Institutions) == 0 && len(up.Diff.Removed.Institutions) == 0 {
		return nil, nil
	}
	return SharedInstitutions(ctx, store, &up.Plugin)
}

// Upgrade applies a confirmed upgrade: the new Plugin and a grant of exactly
// what it requests. Like PrepareUpgrade, it refuses a version that declares
// a browser path while another instance declares one (D-114), and one that
// names a Secret another instance names (D-89, D-182).
func Upgrade(ctx context.Context, store InstanceStore, up *UpgradeProposal) error {
	if err := checkUpgrade(ctx, store, &up.Plugin, &up.Grant); err != nil {
		return fmt.Errorf("upgrade %q: %w", up.Plugin.Name, err)
	}
	if err := store.Update(ctx, &up.Plugin, &up.Grant); err != nil {
		return fmt.Errorf("upgrade %q: %w", up.Plugin.Name, err)
	}
	return nil
}
