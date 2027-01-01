//go:build e2e

package e2e

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/arkadiuss/openfief/internal/plugins/operator/v1alpha1"
)

// The upgrade run's treasury bond connector: the published release installs it as "treasury-bonds", and this
// checkout's catalog names the plugin pl-treasury-bonds and its institution likewise. The owner keeps the instance,
// by its name, and upgrades its image.
const (
	// publishedBonds is the published release's catalog name of the connector, and so the instance's name.
	publishedBonds = "treasury-bonds"
	// publishedBondsInstitution is the institution the published release stores for the registry, and renamedBonds
	// the one this checkout stores.
	publishedBondsInstitution = "treasury-bonds"
	renamedBonds              = "pl-treasury-bonds"
	// bondsNoSources points every source the connector reads at a host that never resolves (.invalid), so the run
	// calls no institution and every sync fails the same way.
	bondsNoSources = `{"gusBaseUrl": "https://bonds.invalid", "nbpBaseUrl": "https://bonds.invalid", ` +
		`"govPlBaseUrl": "https://bonds.invalid", "daneGovPlBaseUrl": "https://bonds.invalid"}`
)

// installPublishedBonds installs the published release's treasury bond connector with that release's own CLI, at the
// release's version, and waits until it is ready.
func installPublishedBonds(t *testing.T, k *kube) {
	t.Helper()
	config := filepath.Join(t.TempDir(), "bonds.json")
	if err := os.WriteFile(config, []byte(bondsNoSources), 0o600); err != nil {
		t.Fatalf("writing the connector's config: %v", err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), cliTimeout)
	defer cancel()
	install := exec.CommandContext(ctx, publishedCLI, "plugin", "install", publishedBonds, "--version", publishedVersion, "--yes")
	install.Args = append(install.Args, "--config", config)
	cliRun(t, install)
	waitPluginReady(t, k, publishedBonds)
	if got := bondAccounts(t, k); len(got) == 0 || !allEndWith(got, "|"+publishedBondsInstitution) {
		t.Errorf("the published release's bond accounts are %v, want some, all at %s", got, publishedBondsInstitution)
	}
}

// upgradeBondConnector upgrades the installed connector, by the instance name it has, to this checkout's
// pl-treasury-bonds image, as the guide upgrades a plugin, and checks that it is the same instance, ready on the new
// image, that it declares and is granted the renamed institution, that no second instance appeared, that the bond
// accounts are at the renamed institution and that the ledger has the transaction versions it had before. The
// connector's syncs fail, since its sources don't exist.
func upgradeBondConnector(t *testing.T, k *kube, transactionVersions int) {
	t.Helper()
	// Still the published image, and ready beside the new core and operator.
	waitPluginReady(t, k, publishedBonds)
	reg, err := registryFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	img, err := reg.image(t.Context(), bondsImage)
	if err != nil {
		t.Fatal(err)
	}
	want := img.cluster.String()
	ctx, cancel := context.WithTimeout(t.Context(), cliTimeout)
	defer cancel()
	upgrade := exec.CommandContext(ctx, cliPath, "plugin", "upgrade", publishedBonds)
	upgrade.Args = append(upgrade.Args, want, "--yes")
	cliRun(t, upgrade)

	p := waitDeployed(t, k, publishedBonds, want)
	checkRenamedConnector(t, k, p, want)
	checkInstances(t, k)
	if got := bondAccounts(t, k); len(got) == 0 || !allEndWith(got, "|"+renamedBonds) {
		t.Errorf("the bond accounts are %v, want some, all at %s", got, renamedBonds)
	}
	if got, before := queryOne(t, k, `SELECT count(*) FROM ledger.transaction_versions`), strconv.Itoa(transactionVersions); got != before {
		t.Errorf("the ledger holds %s transaction versions after the connector's upgrade, want %s as before the upgrade", got, before)
	}
}

// waitDeployed waits until instance is ready and runs image, and returns it.
func waitDeployed(t *testing.T, k *kube, instance, image string) *v1alpha1.Plugin {
	t.Helper()
	// Ready alone could be the old version kept while the new one waits for approval, so the deployed image counts.
	var p *v1alpha1.Plugin
	err := waitFor(t.Context(), pluginTimeout, func(ctx context.Context) (string, bool, error) {
		got, getErr := k.getPlugin(ctx, instance)
		if getErr != nil {
			return "", false, fmt.Errorf("%w: %w", errRetry, getErr)
		}
		p = got
		ready := meta.FindStatusCondition(got.Status.Conditions, v1alpha1.ConditionReady)
		done := got.Status.Deployed != nil && got.Status.Deployed.Image == image &&
			ready != nil && ready.ObservedGeneration == got.Generation && ready.Status == metav1.ConditionTrue
		return conditionsState(got), done, nil
	})
	if err != nil {
		t.Fatalf("waiting for %s to run %s: %v", instance, image, err)
	}
	return p
}

// checkRenamedConnector checks that the instance names image and that it declares, and its grant approves, the
// renamed institution.
func checkRenamedConnector(t *testing.T, k *kube, p *v1alpha1.Plugin, image string) {
	t.Helper()
	if p.Spec.Image != image {
		t.Errorf("plugin %s names the image %s, want %s", p.Name, p.Spec.Image, image)
	}
	institutions := []string{renamedBonds}
	if got := p.Spec.Manifest.Institutions; !slices.Equal(got, institutions) {
		t.Errorf("plugin %s declares the institutions %v, want %v", p.Name, got, institutions)
	}
	grant, err := k.dynamic.Resource(grantResource()).Namespace(namespace).Get(t.Context(), p.Name, metav1.GetOptions{})
	if err != nil {
		t.Fatalf("getting PluginGrant %s: %v", p.Name, err)
	}
	granted, _, err := unstructured.NestedStringSlice(grant.Object, "spec", "institutions")
	if err != nil || !slices.Equal(granted, institutions) {
		t.Errorf("PluginGrant %s approves the institutions %v (%v), want %v", p.Name, granted, err, institutions)
	}
}

// checkInstances checks that the installed plugins are the two the published release had, by their names.
func checkInstances(t *testing.T, k *kube) {
	t.Helper()
	list, err := k.dynamic.Resource(pluginResource()).Namespace(namespace).List(t.Context(), metav1.ListOptions{})
	if err != nil {
		t.Fatalf("listing the plugins: %v", err)
	}
	names := make([]string, 0, len(list.Items))
	for i := range list.Items {
		names = append(names, list.Items[i].GetName())
	}
	slices.Sort(names)
	want := []string{publishedBonds, uiPlugin}
	slices.Sort(want)
	if !slices.Equal(names, want) {
		t.Errorf("the installed plugins are %v, want %v", names, want)
	}
}

// bondAccounts is the accounts at the treasury bond registry under either of its names, as id|institution.
func bondAccounts(t *testing.T, k *kube) []string {
	t.Helper()
	return queryLines(t, k, `SELECT id || '|' || institution FROM ledger.accounts
		WHERE institution IN ('`+publishedBondsInstitution+`', '`+renamedBonds+`') ORDER BY 1`)
}

// allEndWith reports whether every line ends with suffix.
func allEndWith(lines []string, suffix string) bool {
	return !slices.ContainsFunc(lines, func(l string) bool { return !strings.HasSuffix(l, suffix) })
}

// deleteCredentialsJobs deletes the credentials Jobs of the release that runs, with the install guide's command.
func deleteCredentialsJobs(ctx context.Context, logf func(string, ...any)) error {
	logf("e2e: kubectl delete job: the published release's credentials Job")
	ctx, cancel := context.WithTimeout(ctx, kubectlTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "kubectl", "-n", "openfief", "delete", "job", "-l", "app.kubernetes.io/name=openfief-init-credentials")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("kubectl delete job: %w\n%s", err, out)
	}
	return nil
}
