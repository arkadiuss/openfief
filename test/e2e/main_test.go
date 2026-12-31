//go:build e2e

// Package e2e runs OpenFief the way the demo machine does, on a local kind or
// k3d cluster, and checks it from the outside (docs/dev/testing.md). Run it
// with `task e2e`, after `task e2e:images` has loaded this checkout's images.
//
// TestMain installs, in order: CloudNativePG from its release manifest at the
// version deploy/demo/cnpg pins, the namespace and CRDs (deploy/crds), the
// demo's one-instance cluster openfief-db (deploy/demo/database), the
// suite's trusted signer (a key made for this run, which signs the plugin
// image in the suite's registry, see registry_test.go), with which it also
// builds the openfief CLI from this checkout (buildCLI), the demo's
// application layer (deploy/demo/openfief through overlays/openfief, which
// only swaps the images, points the demo's ui instance at the UI's signed
// image in the suite's registry and admits the suite's client pod), and two
// client pods (testdata/clients.yaml). Each test then waits for its own condition,
// with a deadline, and on failure logs the cluster's pods and events, the
// pods that aren't ready, the plugins and their allow-lists, and the logs of
// the core, the operator, the plugins, the demo loader, the database and
// CloudNativePG.
//
// With OPENFIEF_E2E_BUNDLE set, TestMain installs the release bundle in that
// directory instead, as an owner installs a release, and only the TestBundle
// tests run (bundle_test.go); task e2e runs that first, then the upgrade run, then the demo run.
//
// With OPENFIEF_E2E_UPGRADE set too, TestMain installs the published release that scripts/release-fetch.sh downloaded
// and verified into .bin/e2e/published instead, and only TestUpgrade runs: it seeds that install and upgrades it in
// place to the bundle in OPENFIEF_E2E_BUNDLE (upgrade_test.go).
package e2e

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	storagev1 "k8s.io/api/storage/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/arkadiuss/openfief/internal/plugins"
	"github.com/arkadiuss/openfief/internal/plugins/egress"
)

const (
	// cnpgManifestEnv names the CloudNativePG release manifest that task e2e
	// downloaded and checked against its pinned sha256.
	cnpgManifestEnv = "OPENFIEF_E2E_CNPG_MANIFEST"
	// installTimeout bounds the whole installation, historyTimeout included. The -timeout that task e2e and task
	// e2e:ghostfolio give a run is at least ten minutes longer, for the tests after it.
	installTimeout = 16 * time.Minute
	// rolloutTimeout bounds the CloudNativePG operator's rollout and the
	// client pods' start.
	rolloutTimeout = 5 * time.Minute
	// databaseTimeout bounds the wait for the openfief-db cluster to be ready.
	databaseTimeout = 8 * time.Minute
	// webhookTimeout bounds retries of an apply that CloudNativePG's webhook
	// refuses while it starts.
	webhookTimeout = 2 * time.Minute
	// localPath is the storage class the demo's database asks for.
	localPath = "local-path"
)

// The repository's manifests, relative to this package.
const (
	crdsDir     = "../../deploy/crds"
	databaseDir = "../../deploy/demo/database"
	openfiefDir = "overlays/openfief"
	routesDir   = "overlays/routes"
	clientsFile = "testdata/clients.yaml"
)

var (
	// errNoManifest reports a run without the CloudNativePG manifest.
	errNoManifest = errors.New(cnpgManifestEnv + " is not set; run the suite with task e2e")
	// errNoStorageClass reports a cluster with neither local-path nor a
	// default storage class.
	errNoStorageClass = errors.New("no local-path and no default storage class (D-12 needs a storage class)")
)

// cnpgCluster is CloudNativePG's Cluster resource.
func cnpgCluster() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: "postgresql.cnpg.io", Version: "v1", Resource: "clusters"}
}

func TestMain(m *testing.M) {
	if os.Getenv(upgradeEnv) != "" {
		os.Exit(runUpgrade(m))
	}
	if dir := os.Getenv(bundleEnv); dir != "" {
		os.Exit(runBundle(m, dir))
	}
	ctx, cancel := context.WithTimeout(context.Background(), installTimeout)
	k, err := connect()
	if err == nil {
		err = install(ctx, k, logStderrf)
	}
	cancel()
	if err != nil {
		logStderrf("e2e: installing the stack failed: %v", err)
		if k != nil {
			dctx, dcancel := context.WithTimeout(context.Background(), diagnosticsTimeout)
			k.dumpDiagnostics(dctx, logStderrf)
			dcancel()
		}
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// logStderrf writes one line to stderr, which go test shows as it runs.
func logStderrf(format string, args ...any) {
	if _, err := fmt.Fprintf(os.Stderr, format+"\n", args...); err != nil {
		return // nowhere left to report it
	}
}

// install puts the demo's stack on the cluster in the order of the demo's
// Flux layers, waiting where a later step needs an earlier one running. The
// trusted signer goes in before the application layer, since the operator
// reads it when it starts.
func install(ctx context.Context, k *kube, logf func(string, ...any)) error {
	reg, err := registryFromEnv()
	if err != nil {
		return err
	}
	var (
		signers string
		images  = map[string]plugins.ImageRef{}
		exempt  egress.Exemption
	)
	steps := []func() error{
		func() error { return installCNPG(ctx, k, logf) },
		func() error {
			logf("e2e: applying deploy/crds")
			return k.applyBuild(ctx, exec.CommandContext(ctx, "kustomize", "build", crdsDir))
		},
		func() error { return installDatabase(ctx, k, logf) },
		func() error {
			signer, trustErr := trustSigner(ctx, k, reg, logf)
			signers = signer.signersHash
			if trustErr != nil {
				return trustErr
			}
			for plugin, name := range map[string]string{uiPlugin: uiImage, modelPlugin: modelImage, demoAgentPlugin: agentImage} {
				image, imageErr := reg.image(ctx, name)
				if imageErr != nil {
					return imageErr
				}
				images[plugin] = image.cluster
			}
			// The connector test installs and uninstalls with the CLI, as the
			// bundle run's first run does (connector_test.go).
			return buildCLI(ctx, reg, signer, logf)
		},
		// The proxy's exemption names the fixture's ClusterIP, so the fixture comes first (D-215).
		func() error {
			var fixtureErr error
			exempt, fixtureErr = installEgressFixture(ctx, k, logf)
			return fixtureErr
		},
		func() error { return installApp(ctx, k, logf, editApp(signers, images, exempt)) },
		func() error { return waitModelLayerReady(ctx, k, logf) },
		func() error { return installClients(ctx, k, logf) },
		func() error { return waitDemoHistory(ctx, k, logf) },
	}
	for _, step := range steps {
		if stepErr := step(); stepErr != nil {
			return stepErr
		}
	}
	return nil
}

// waitModelLayerReady waits until the demo's model layer, the Plugin openrouter
// (model-openai at OpenRouter), is Ready. The layer is included and off, with
// no provider key (the owner creates the Secret openrouter--api-key out of band,
// D-205, and no model call is made), so the plugin must start from the optional
// Secret's absence; a provider that needed its key at start would fail here, at
// the install, instead of on the demo after e2e passed.
func waitModelLayerReady(ctx context.Context, k *kube, logf func(string, ...any)) error {
	logf("e2e: waiting for the demo's model layer, Plugin %s, to be ready with the switch off and no key", modelPlugin)
	if _, err := awaitPluginReady(ctx, k, modelPlugin); err != nil {
		return fmt.Errorf("waiting for the model layer, Plugin %s: %w", modelPlugin, err)
	}
	return nil
}

// waitDemoHistory waits until the demo-seed Job has loaded the demo and played its agent's history (D-300). No test may
// start before: the history takes a database without a passkey or a fief for its start, and the core wakes no agent and
// sends no order until it is complete.
func waitDemoHistory(ctx context.Context, k *kube, logf func(string, ...any)) error {
	logf("e2e: waiting for the Job %s to load the demo and play its agent's history", seedJob)
	if err := seedComplete(ctx, k, historyTimeout); err != nil {
		return fmt.Errorf("waiting for the demo's data and its agent's history: %w", err)
	}
	return nil
}

// installCNPG installs CloudNativePG from the release manifest that task e2e
// checked, and waits for its operator and the demo's storage class.
func installCNPG(ctx context.Context, k *kube, logf func(string, ...any)) error {
	manifestPath := os.Getenv(cnpgManifestEnv)
	if manifestPath == "" {
		return errNoManifest
	}
	logf("e2e: installing CloudNativePG from %s", manifestPath)
	root, err := os.OpenRoot(filepath.Dir(manifestPath))
	if err != nil {
		return fmt.Errorf("opening the CloudNativePG manifest's directory: %w", err)
	}
	manifest, err := root.ReadFile(filepath.Base(manifestPath))
	if closeErr := root.Close(); err == nil && closeErr != nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("reading the CloudNativePG manifest: %w", err)
	}
	if applyErr := applyCNPG(ctx, k, manifest); applyErr != nil {
		return applyErr
	}
	return k.ensureLocalPath(ctx, logf)
}

// applyCNPG applies CloudNativePG's release manifest and waits for its
// operator.
func applyCNPG(ctx context.Context, k *kube, manifest []byte) error {
	if err := k.apply(ctx, manifest); err != nil {
		return err
	}
	return waitCNPG(ctx, k)
}

// waitCNPG waits until CloudNativePG's operator is available.
func waitCNPG(ctx context.Context, k *kube) error {
	if err := waitFor(ctx, rolloutTimeout, k.deploymentAvailable("cnpg-system", "cnpg-controller-manager")); err != nil {
		return fmt.Errorf("waiting for the CloudNativePG operator: %w", err)
	}
	return nil
}

// installDatabase applies the demo's database, after the CRDs made OpenFief's
// namespace, and waits until the database is ready.
func installDatabase(ctx context.Context, k *kube, logf func(string, ...any)) error {
	database, err := build(exec.CommandContext(ctx, "kustomize", "build", databaseDir))
	if err != nil {
		return err
	}
	return applyDatabase(ctx, k, logf, databaseDir, database)
}

// applyDatabase applies database, the manifests of the openfief-db cluster
// that source names, retrying while CloudNativePG's webhook starts, and
// waits until the cluster is ready.
func applyDatabase(ctx context.Context, k *kube, logf func(string, ...any), source string, database []byte) error {
	logf("e2e: applying %s", source)
	if err := retry(ctx, webhookTimeout, func() error { return k.apply(ctx, database) }); err != nil {
		return fmt.Errorf("applying the database: %w", err)
	}
	return waitDatabase(ctx, k, logf)
}

// waitDatabase waits until the openfief-db cluster is ready.
func waitDatabase(ctx context.Context, k *kube, logf func(string, ...any)) error {
	logf("e2e: waiting for the openfief-db cluster")
	err := waitFor(ctx, databaseTimeout, func(ctx context.Context) (string, bool, error) {
		ready, condErr := k.conditionTrue(ctx, cnpgCluster(), namespace, "openfief-db", "Ready")
		return "not ready", ready, condErr
	})
	if err != nil {
		return fmt.Errorf("waiting for the openfief-db cluster: %w", err)
	}
	return nil
}

// isCore picks the core's Deployment. installApp applies it after every other object of the layer, the plugins
// included: the core's start runs the cutover (D-209) once, which gives the household grant to the view plugins
// installed by then, so a Plugin created a second after the core started, as the layer's order did, is left
// without one for good and the UI's own token views nothing (TestGrantsLimitWhatAScriptTokenViews).
func isCore(obj *unstructured.Unstructured) bool {
	return obj.GetKind() == "Deployment" && obj.GetName() == coreDeployment
}

// installApp applies the demo's application layer, each object changed by
// edit first and the core last, and, on k3s, the demo's route through Traefik.
func installApp(ctx context.Context, k *kube, logf func(string, ...any), edit func(*unstructured.Unstructured) error) error {
	logf("e2e: applying the demo's application layer")
	app, err := build(exec.CommandContext(ctx, "kustomize", "build", openfiefDir))
	if err != nil {
		return err
	}
	if applyErr := k.applyEdited(ctx, app, edit, isCore); applyErr != nil {
		return applyErr
	}
	isK3s, err := k.isK3s(ctx)
	if err != nil || !isK3s {
		return err
	}
	logf("e2e: k3s: applying the demo's route through Traefik")
	return k.applyBuild(ctx, exec.CommandContext(ctx, "kustomize", "build", routesDir))
}

// installClients applies the client pods and waits until they run.
func installClients(ctx context.Context, k *kube, logf func(string, ...any)) error {
	logf("e2e: starting the client pods")
	clients, err := os.ReadFile(clientsFile)
	if err != nil {
		return fmt.Errorf("reading the client pods: %w", err)
	}
	if applyErr := k.apply(ctx, clients); applyErr != nil {
		return applyErr
	}
	for _, pod := range []string{clientPod, outsiderPod} {
		err = waitFor(ctx, rolloutTimeout, func(ctx context.Context) (string, bool, error) {
			p, getErr := k.clients.CoreV1().Pods(clientNamespace).Get(ctx, pod, metav1.GetOptions{})
			if getErr != nil {
				return "", false, fmt.Errorf("%w: %w", errRetry, getErr)
			}
			state, stuck := podState(p)
			return state, podReady(p), stuck
		})
		if err != nil {
			return fmt.Errorf("waiting for client pod %s: %w", pod, err)
		}
	}
	return nil
}

// isK3s reports whether the cluster is k3s (k3d), the distribution the demo
// machine runs, by its nodes' kubelet version.
func (k *kube) isK3s(ctx context.Context) (bool, error) {
	nodes, err := k.clients.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return false, fmt.Errorf("listing nodes: %w", err)
	}
	for i := range nodes.Items {
		if strings.Contains(nodes.Items[i].Status.NodeInfo.KubeletVersion, "+k3s") {
			return true, nil
		}
	}
	return false, nil
}

// deploymentAvailable checks that Deployment ns/name is available.
func (k *kube) deploymentAvailable(ns, name string) check {
	return func(ctx context.Context) (string, bool, error) {
		d, err := k.clients.AppsV1().Deployments(ns).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return "", false, fmt.Errorf("%w: %w", errRetry, err)
		}
		for _, c := range d.Status.Conditions {
			if c.Type == appsv1.DeploymentAvailable && c.Status == corev1.ConditionTrue && d.Status.AvailableReplicas > 0 {
				return "available", true, nil
			}
		}
		return fmt.Sprintf("%d of %d replicas available", d.Status.AvailableReplicas, d.Status.Replicas), false, nil
	}
}

// ensureLocalPath makes sure the storage class the demo's database asks for
// exists. k3s ships local-path; kind ships the same provisioner as its
// default class under another name, so a copy named local-path is added.
func (k *kube) ensureLocalPath(ctx context.Context, logf func(string, ...any)) error {
	classes := k.clients.StorageV1().StorageClasses()
	_, err := classes.Get(ctx, localPath, metav1.GetOptions{})
	if err == nil {
		return nil
	}
	if !apierrors.IsNotFound(err) {
		return fmt.Errorf("getting storage class %s: %w", localPath, err)
	}
	list, err := classes.List(ctx, metav1.ListOptions{})
	if err != nil {
		return fmt.Errorf("listing storage classes: %w", err)
	}
	for i := range list.Items {
		sc := &list.Items[i]
		if sc.Annotations["storageclass.kubernetes.io/is-default-class"] != "true" {
			continue
		}
		copied := &storagev1.StorageClass{
			ObjectMeta:        metav1.ObjectMeta{Name: localPath},
			Provisioner:       sc.Provisioner,
			Parameters:        sc.Parameters,
			ReclaimPolicy:     sc.ReclaimPolicy,
			VolumeBindingMode: sc.VolumeBindingMode,
		}
		logf("e2e: adding storage class %s, a copy of the default class %s (%s)", localPath, sc.Name, sc.Provisioner)
		if _, err := classes.Create(ctx, copied, metav1.CreateOptions{FieldManager: fieldManager}); err != nil {
			return fmt.Errorf("creating storage class %s: %w", localPath, err)
		}
		return nil
	}
	return errNoStorageClass
}
