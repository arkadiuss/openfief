package plugins_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/arkadiuss/openfief/internal/plugins"
)

const (
	oldBondImage = "registry.example.com/openfief/treasury-bonds@" + digestA
	newBondImage = "registry.example.com/openfief/pl-treasury-bonds@" + digestB
)

// bondCatalog holds a release of the bond connector under its name before
// the rename and one under the name after it.
func bondCatalog(t *testing.T) plugins.Catalog {
	t.Helper()
	entry := func(name, version, image string) plugins.CatalogEntry {
		img, err := plugins.ParseImageRef(image)
		if err != nil {
			t.Fatalf("image: %v", err)
		}
		return plugins.CatalogEntry{Name: name, Version: version, Image: img, Publisher: plugins.Signer{
			Name: "example", Kind: plugins.SignerPublisher, Identity: keyless(issuerExample, subjectCI),
		}}
	}
	return plugins.Catalog{Entries: []plugins.CatalogEntry{
		entry("treasury-bonds", "2026.11.0", oldBondImage),
		entry("pl-treasury-bonds", "2026.11.1", newBondImage),
	}}
}

func TestResolveUpgradeSourceOfARenamedPlugin(t *testing.T) {
	t.Parallel()
	c := bondCatalog(t)
	unpinned := "registry.example.com/openfief/treasury-bonds@sha256:" + strings.Repeat("d", 64)
	tests := []struct{ name, current, version, want string }{
		{name: "the old image to the renamed plugin", current: oldBondImage, version: "2026.11.1", want: newBondImage},
		{name: "found by the old repository", current: unpinned, version: "2026.11.1", want: newBondImage},
		{name: "a version under the old name stays reachable", current: oldBondImage, version: "2026.11.0", want: oldBondImage},
		{name: "and from the renamed image too", current: newBondImage, version: "2026.11.0", want: oldBondImage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			current, err := plugins.ParseImageRef(tt.current)
			if err != nil {
				t.Fatalf("current: %v", err)
			}
			got, err := plugins.ResolveUpgradeSource(&c, current, tt.version)
			if err != nil {
				t.Fatalf("ResolveUpgradeSource: %v", err)
			}
			if got.Image.String() != tt.want {
				t.Errorf("image = %s, want %s", got.Image, tt.want)
			}
		})
	}
}

func TestResolveInstallOfARenamedPlugin(t *testing.T) {
	t.Parallel()
	c := bondCatalog(t)
	_, err := plugins.ResolveInstallVersion(&c, "treasury-bonds", "2026.11.1")
	if !errors.Is(err, plugins.ErrNotInCatalog) || !strings.Contains(err.Error(), "install pl-treasury-bonds") {
		t.Errorf("error = %v, want ErrNotInCatalog naming pl-treasury-bonds", err)
	}
	_, neither := plugins.ResolveInstallVersion(&c, "treasury-bonds", "2027.1.0")
	if !errors.Is(neither, plugins.ErrNotInCatalog) || strings.Contains(neither.Error(), "pl-treasury-bonds") {
		t.Errorf("error = %v, want no other name for a version neither has", neither)
	}
	src, err := plugins.ResolveInstallVersion(&c, "treasury-bonds", "2026.11.0")
	if err != nil || src.Image.String() != oldBondImage {
		t.Errorf("the old version = %s, %v, want %s", src.Image, err, oldBondImage)
	}
}

// TestUpgradeToARenamedPlugin: the same instance takes the image of another
// repository, signed by OpenFief's CI as the one before, and the owner is
// shown the institution it changes.
func TestUpgradeToARenamedPlugin(t *testing.T) {
	t.Parallel()
	c := bondCatalog(t)
	current := samplePlugin()
	current.Name, current.Image = "treasury-bonds", oldBondImage
	current.Manifest.Institutions = []string{"treasury-bonds"}
	image, err := plugins.ParseImageRef(oldBondImage)
	if err != nil {
		t.Fatalf("current: %v", err)
	}
	src, err := plugins.ResolveUpgradeSource(&c, image, "2026.11.1")
	if err != nil {
		t.Fatalf("ResolveUpgradeSource: %v", err)
	}
	next := samplePlugin().Manifest
	next.Institutions = []string{"pl-treasury-bonds"}
	signed := plugins.SignedImage{Image: src.Image, Manifest: next, Signatures: []plugins.SignerIdentity{openFiefCISigned()}}
	policy, err := plugins.NewTrustPolicy(plugins.Catalog{}, nil)
	if err != nil {
		t.Fatalf("policy: %v", err)
	}
	if _, trustErr := policy.Decide(&signed, nil); trustErr != nil {
		t.Fatalf("Decide: %v", trustErr)
	}
	p, g, err := plugins.PlanUpgrade(&current, &signed, nil)
	if err != nil {
		t.Fatalf("PlanUpgrade: %v", err)
	}
	if p.Name != "treasury-bonds" || p.Image != newBondImage {
		t.Errorf("plugin %s on %s, want the same instance on the renamed image", p.Name, p.Image)
	}
	from, to := current.Requested(), g.Permissions
	want := plugins.PermissionsDiff{
		Added:   plugins.Permissions{Institutions: []string{"pl-treasury-bonds"}},
		Removed: plugins.Permissions{Institutions: []string{"treasury-bonds"}},
	}
	if diff := cmp.Diff(want, plugins.DiffPermissions(&from, &to)); diff != "" {
		t.Errorf("diff (-want +got):\n%s", diff)
	}
}

func TestResolveInstallSourceOfARenamedPlugin(t *testing.T) {
	t.Parallel()
	c := bondCatalog(t)
	c.Entries = append(c.Entries, plugins.CatalogEntry{Name: "treasury-bonds", Version: "2026.10.0", Image: c.Entries[0].Image})
	_, err := plugins.ResolveInstallSource(&c, "treasury-bonds")
	if !errors.Is(err, plugins.ErrAmbiguousCatalogName) || !strings.Contains(err.Error(), "later versions are named pl-treasury-bonds") {
		t.Errorf("error = %v, want the versions and the later name", err)
	}
}
