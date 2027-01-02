---
title: Operator
description: How the Kubernetes operator turns Plugin and PluginGrant resources into isolated plugin workloads, and checks each image's signature before it runs.
covers:
  - internal/plugins/operator/**
  - internal/plugins/kube/**
  - cmd/operator/**
  - deploy/crds/**
  - deploy/operator/**
  - internal/plugins/cosign/**
  - cmd/sigstore-trusted-root/**
---

The operator runs OpenFief's plugins on Kubernetes (D-13). It watches two custom resources in the `openfief` namespace, `Plugin` and `PluginGrant`, and runs each plugin with only what both allow, as a locked-down [workload](../glossary.md). The operator makes no decisions of its own: the `internal/plugins` package decides, and the operator maps each decision onto Kubernetes objects. It deploys an image only when a [trusted signer](../glossary.md) signed its digest and the image's signed manifest label matches what the `Plugin` declares, checked offline with sigstore-go.

## Concepts

**Custom resources and CRDs.** Kubernetes stores objects of built-in types such as Pods and Services. A CustomResourceDefinition (CRD) adds a new type to the API server, with an OpenAPI schema that the server checks on every write. CRDs replaced ThirdPartyResources in Kubernetes 1.7 (2017) and reached `apiextensions.k8s.io/v1` in 1.16. OpenFief defines exactly two, `Plugin` and `PluginGrant`, in group `openfief.io`, version `v1alpha1` (D-55). The Go types are the source of truth. controller-gen, from the Kubebuilder project, reads markers in their comments and generates the CRD YAML, the deepcopy code and the operator's Role.

**The operator pattern and the reconcile loop.** CoreOS introduced operators in 2016: a controller that encodes how to run one piece of software, driven by its own custom resources. The loop underneath comes from Google's Borg and Omega, as described in "Borg, Omega, and Kubernetes" (Burns et al., 2016). Controllers repeatedly compare the desired state with the observed state and act to remove the difference. The loop is *level-triggered*: it reacts to the current state, not to the event that changed it. A missed or repeated event does no harm, because the next pass looks at everything again. So `Reconcile` gets only a name, re-reads everything and is safe to run any number of times.

**Desired and observed state.** By convention, `spec` holds what someone wants and `status` holds what the controller saw and did. Here the vendor's request (image, [manifest](../glossary.md), config) is the `Plugin`'s spec. The owner's approval is a separate object, the `PluginGrant`, so editing the vendor's half can't change what the owner consented to (D-16). The `Plugin`'s status records which version actually runs and with which [effective permissions](../glossary.md).

**Owner references and garbage collection.** An object can name its owners in `metadata.ownerReferences`. When an owner is deleted, the cluster's garbage collector deletes what it owns, whether or not the operator is running. The operator makes each `Plugin` the controlling owner of every object it creates for it. controller-runtime also uses these references to route an event on an owned object back to its `Plugin`.

**Status conditions.** A condition is one typed status line: `type`, `status` (`True`, `False` or `Unknown`), a CamelCase `reason`, a readable `message`, the `observedGeneration` it describes and when it last changed. Kubernetes standardized this shape as `metav1.Condition` in 1.19. `kubectl get plugins` shows a `Plugin`'s three conditions as columns.

**Namespace-scoped RBAC and least privilege.** Kubernetes RBAC grants verbs on resources to an identity, through a Role (one namespace) or a ClusterRole (the whole cluster). Least privilege (Saltzer and Schroeder, 1975) gives each part only the rights its job needs. D-15 limits the operator to a Role in `openfief`, so it can't see or change anything elsewhere. Installing CRDs is a cluster-wide act, so a cluster admin does it once. Plugins get even less: a ServiceAccount with no Kubernetes API token at all.

**Server-side apply.** The operator writes objects with server-side apply. It sends only the fields it wants, and the API server records which *field manager* owns each field. A later apply by the same manager with fewer fields removes the ones it dropped. The operator uses this to own its objects outright, and to give each plugin's entry in the shared allow-list ConfigMap its own manager.

**Signed images and OCI referrers.** The [Plugins](plugins.md) page explains Sigstore, keyless signing and the three kinds of trusted signer (D-45). The operator's part is finding and checking signatures. `cosign sign` (v3) writes a Sigstore *bundle*: the signature, the signer's certificate and the transparency-log proof in one document. It stores the bundle in the registry as an OCI *referrer*, an artifact whose `subject` is the image digest, listed by the Referrers API of the OCI distribution spec 1.1 or, where a registry lacks it, under a `sha256-<hex>` tag. A bundle carries its own proofs, so checking it needs the trust root but no call to Sigstore's servers (D-56).

## How it works

### Packages and binaries

| Path | What it holds |
|---|---|
| `internal/plugins/operator/v1alpha1` | The API: `Plugin`, `PluginGrant`, `Manifest`, `Permissions`, `PluginStatus` and the condition names ([types.go](../../internal/plugins/operator/v1alpha1/types.go), [groupversion.go](../../internal/plugins/operator/v1alpha1/groupversion.go)); generated deepcopy code |
| `internal/plugins/operator` | The adapter: `PluginReconciler` ([reconciler.go](../../internal/plugins/operator/reconciler.go)), watches and `GrantReconciler` ([setup.go](../../internal/plugins/operator/setup.go)), status ([status.go](../../internal/plugins/operator/status.go)), resource-to-domain conversion ([convert.go](../../internal/plugins/operator/convert.go)), `BuildObjects` ([objects.go](../../internal/plugins/operator/objects.go)), `ClusterFromServices` ([cluster.go](../../internal/plugins/operator/cluster.go)), `ValidateConfig` ([config.go](../../internal/plugins/operator/config.go)), `ImageVerifier` and `PolicyVerifier` ([verify.go](../../internal/plugins/operator/verify.go)), `SigningKeysPublisher` and `IssuerDiscovery` ([signingkeys.go](../../internal/plugins/operator/signingkeys.go)) |
| `internal/plugins` | The pure domain it calls: `PlanRollout`, `Effective`, `NeedsApproval`, `Compile`, `ParseImageRef`, `EncodeAllowLists`, `TrustPolicy`, `ParseManifestLabel`; the embedded catalog is `internal/plugins/catalog`, which each release fills with its first-party plugins (D-88) |
| `internal/plugins/cosign` | The signature adapter: `Verifier.Inspect` finds an image's bundles and verifies them with sigstore-go, then reads its manifest label ([verifier.go](../../internal/plugins/cosign/verifier.go), [registry.go](../../internal/plugins/cosign/registry.go)); `TrustedRoot` embeds Sigstore's public-good trust root ([trustroot.go](../../internal/plugins/cosign/trustroot.go)). The `openfief` CLI uses the same `Verifier`. `cosign/cosigntest` is test support for code outside the package: an in-memory registry and images signed with a fresh key as `cosign sign --key` stores them; its `Key`, made in memory and never written anywhere, also signs images in a real registry, as the end-to-end suite does ([cosigntest.go](../../internal/plugins/cosign/cosigntest/cosigntest.go)) |
| `internal/plugins/kube` | The plugins context's Kubernetes adapter outside the operator. For the egress proxy: `AllowLists` follows the ConfigMap the operator writes ([allowlists.go](../../internal/plugins/kube/allowlists.go)); `TokenReviewer` checks plugin tokens for one audience, `openfief-egress` in the proxy ([tokenreview.go](../../internal/plugins/kube/tokenreview.go)). For the `openfief` CLI ([instances.go](../../internal/plugins/kube/instances.go)): `Instances` creates, lists and deletes the `Plugin`, `PluginGrant` and Secrets of an instance with the owner's kubeconfig, and for `plugin upgrade` reads them back (`Get`) and replaces their specs (`Update`, [upgrade.go](../../internal/plugins/kube/upgrade.go), D-90); `OwnerSigners` reads `openfief-trusted-signers` as the operator does; `Resources` and `ResourcesYAML` build the resources an install applies or prints. See [Installing with the CLI](plugins.md#installing-with-the-cli) |
| `cmd/operator` | Wiring: flags, a controller-runtime manager whose cache sees only `openfief`, leader election through a Lease, the trust policy and verifier (`imageVerifier`), the signing keys publisher ([main.go](../../cmd/operator/main.go)); a distroless, non-root image ([Dockerfile](../../cmd/operator/Dockerfile)) |
| `cmd/sigstore-trusted-root` | `task trustroot:update`: refreshes `trusted_root.json` through TUF ([main.go](../../cmd/sigstore-trusted-root/main.go)) |
| `deploy/crds`, `deploy/operator` | Install manifests: the namespace and CRDs; the operator's ServiceAccount, Role, RoleBinding and Deployment |

One reconcile converts the resources into `plugins.Plugin` and `plugins.Grant`, asks `plugins.PlanRollout` which version runs, has `plugins.Compile` turn its effective permissions into a `plugins.Workload`, and only then builds Kubernetes objects with `BuildObjects`.

### The resources and what the operator owns

```mermaid
classDiagram
  direction LR
  class Plugin {
    metadata.name : the instance name
    spec.image : repository@sha256 digest
    spec.manifest : capabilities, egress, secrets, dataTiers, configSchema (optional), browserPath, egressFromConfig, clusterService, crossCheckPrices, statementFiles, marketData, fiefInstruments, institutions, bondTerms, indexLevels, indexReadings
    spec.config : JSON object
    spec.clusterService : namespace, service, port
    spec.extraCa : bool
    spec.caBundleSha256 : string
    status.conditions : Ready, UpToDate, ApprovalRequired, SignatureVerified, CABundleMissing
    status.deployed : the PluginSpec that runs now, none while another image starts
    status.lastDeployed : the PluginSpec that ran last, while another image starts or an outage stops it
    status.effective : Permissions
    status.pendingApproval : Permissions
    status.signature : trust, signerKind, signer
  }
  class PluginGrant {
    metadata.name : same as its Plugin
    spec : capabilities, egress, secrets, dataTiers, browserPaths, clusterServices, marketData, fiefInstruments, bondTerms, indexLevels, indexReadings, institutions
    status.conditions : Valid
  }
  class ServiceAccount {
    name : plugin-NAME
    automountServiceAccountToken : false
  }
  class PluginConfigMap {
    name : plugin-NAME-config
    config.json : spec.config
  }
  class Service {
    name : plugin-NAME
    type : ClusterIP, port connect
  }
  class NetworkPolicy {
    name : plugin-NAME
    default deny, ingress and egress
  }
  class Deployment {
    name : plugin-NAME
    replicas 1, strategy Recreate
    token openfief-core : always
    token openfief-egress : only with granted egress
  }
  class AllowListConfigMap {
    name : openfief-egress-allowlist
    one key per running plugin
  }
  class Secret {
    created by the owner
  }
  PluginGrant ..> Plugin : approves, paired by name
  Plugin *-- ServiceAccount : owns
  Plugin *-- PluginConfigMap : owns
  Plugin *-- Service : owns
  Plugin *-- NetworkPolicy : owns
  Plugin *-- Deployment : owns
  Plugin ..> AllowListConfigMap : its key, own field manager
  Deployment ..> ServiceAccount : runs as
  Deployment ..> PluginConfigMap : OPENFIEF_CONFIG
  Deployment ..> Secret : mounts read-only if granted
```

The CRD schema rejects bad input before the operator sees it. Names must be lower-case DNS labels of at most 56 characters starting with a letter, so `plugin-<name>` fits a 63-character Service name. `spec.image` must match `^[^@]+@sha256:[0-9a-f]{64}$`. Capabilities are `connector`, `view`, `model-provider` or `agent`; egress lists hold at most 64 [egress hosts](../glossary.md). A manifest's `browserPath` and a grant's `browserPaths` (at most 8) are paths starting with `/` of at most 256 bytes; the domain checks the rest, such as never claiming a path the core serves itself. The effective one appears in `status.effective.browserPaths`, which is what the core reads to proxy browsers to a view plugin (D-81). The operator then validates everything again in the domain, where rules such as "no wildcard hosts" live, because a CRD schema can't express them all.

The operator's own NetworkPolicy, [networkpolicy.yaml](../../deploy/operator/networkpolicy.yaml), admits no ingress at all: nothing calls it, and its probes come from the node (D-184). The operator never creates a Secret (D-29) and its Role can't even read one: it only names the owner's Secrets in the pod spec, each `<instance>--<role>` (D-89). That holds for an instance's extra CA bundle too: the owner's CLI computes its checksum and stamps it on the `Plugin`, so the operator learns of a new bundle without reading it. It refuses a `Plugin` named `openfief` or `openfief-*` and a grant naming a Secret that starts with `openfief-`, so it never mounts one of the platform's Secrets (D-182). That safety rests on the reserved `openfief-` names alone, not on any label the owner puts on a Secret: the operator can't read Secrets, so it can't see their labels, and a label would only be the owner's word. The allow-list ConfigMap has no owner reference; each plugin's key is applied by its own field manager, `openfief-operator/allowlist/<name>`.

**An in-cluster service (D-74).** A manifest may carry `clusterService` (with a `description`), asking for one service in the cluster that the owner picks at install, such as a Ghostfolio running next to OpenFief. The owner's pick is the `Plugin`'s `spec.clusterService` (`namespace`, `service`, `port`, never the `openfief` namespace), and the grant approves exactly it in `clusterServices` (at most one). When both hold it, the operator reads that Service in its own namespace, uncached through the manager's API reader, since its cache sees only `openfief` (D-15). It can, because the owner's install created a Role and RoleBinding there, `openfief-plugin-<instance>`, letting the operator's ServiceAccount `get` that one Service and nothing else. `Cluster.AddClusterService` takes the Service's ClusterIP, its pod selector and the numeric `targetPort` behind the granted port; a headless Service, one without a selector, without that port, or with a named `targetPort` is unusable. The compiled workload then gets an egress rule to that Service's pods (a namespace selector on `kubernetes.io/metadata.name` plus the Service's selector) on that pod port, and `OPENFIEF_CLUSTER_SERVICE_ADDRESS=<ClusterIP>:<port>`, so no DNS is needed. That traffic doesn't go through the egress proxy and gets no allow-list entry; with egress hosts too, the ClusterIP is added to `NO_PROXY`. When the Service can't be read, nothing runs: `Ready` is `False` with `ClusterUnavailable`, and the reconcile is retried every minute, since the operator doesn't watch Services outside `openfief`.

What `BuildObjects` puts in the pod ([objects.go](../../internal/plugins/operator/objects.go)):

- **Identity.** The ServiceAccount mounts no API token. Every pod gets a projected token with audience `openfief-core` at `/var/run/secrets/openfief/token` (D-27), named by `OPENFIEF_TOKEN_FILE`. Only when an egress host is granted, it gets a second one with audience `openfief-egress` at `/var/run/secrets/openfief-egress/token` (D-63), named by `OPENFIEF_EGRESS_TOKEN_FILE`. Both last 3600 seconds and the kubelet renews them. With separate audiences, the proxy never sees a token the core would accept. That ServiceAccount is the [plugin identity](../glossary.md).
- **Addresses.** `OPENFIEF_CORE_ADDRESS` is the core Service's ClusterIP and `connect` port, the core's plugin port (D-115), because plugins have no DNS (D-32). `OPENFIEF_LISTEN_PORT` is the plugin port (8080 by default). Only when an egress host is granted, `HTTPS_PROXY` points at the egress proxy's ClusterIP and `NO_PROXY` at the core. Only with a granted in-cluster service, `OPENFIEF_CLUSTER_SERVICE_ADDRESS` is that Service's ClusterIP and port (D-74).
- **Secrets.** Each granted Secret, `<instance>--<role>`, is a read-only volume at the manifest's mount path. One the manifest marks `optional` is an optional volume: the pod starts while the owner hasn't created the Secret and sees an empty directory, which is how a connector's extra CA bundle, `<instance>--ca-bundle`, stays a choice ([Plugins](plugins.md#endpoints-base-url-and-extra-ca-bundle)). Every other Secret has to exist before the pod starts. The CA bundle, role `ca-bundle`, is mounted only when the `Plugin`'s `spec.extraCa` says the owner expects one: `plugins.Effective` leaves it out otherwise, though the grant approves it either way, so turning `extraCa` on needs no new approval.
- **Hardening.** Non-root, read-only root filesystem, every Linux capability dropped, no privilege escalation, seccomp `RuntimeDefault`, no service links. These settings meet the `restricted` Pod Security Standard the namespace enforces.
- **Resources (D-182).** The plugin container requests 50m CPU and 64Mi of memory and is limited to 500m CPU and 256Mi (`pluginResources`). OpenFief runs on one small node next to its PostgreSQL, so a plugin that leaks memory is killed alone at its limit, and one that spins is throttled, instead of starving the node and the database. Every plugin gets the same size; a manifest can't ask for more.
- **Go's memory limit (D-189).** `GOMEMLIMIT` is nine tenths of the container's memory limit, in bytes (`GoMemLimit`: 241591905 for 256Mi), so a Go plugin's garbage collector works harder as the heap nears the limit instead of the kernel killing the container past it. The tenth left over is for what the kernel counts against the container but the Go runtime doesn't, such as the binary's mapped pages, and for garbage not yet collected. The operator always sets it: a manifest has no environment variables to set it with, and a value an image's own `ENV` sets is replaced, because only the operator knows the limit. A plugin not written in Go ignores it.
- **Rollouts.** One replica with the `Recreate` strategy, so an old pod never runs beside a new one with other permissions. A SHA-256 of the config in a pod annotation makes a config change replace the pod. While the pod mounts an extra CA bundle and the `Plugin` carries a stamp, a second annotation, `openfief.io/ca-bundle-sha256`, copies `spec.caBundleSha256` (`StampCABundle`), so setting a new bundle with the CLI replaces the pod too, and the plugin reads the new one when it starts. The stamp comes from the `Plugin`'s current spec even while an older version runs, since it changes no permission.

The NetworkPolicy denies both directions by default. It admits ingress only from the core's pods on the plugin port, allows egress to the core's pods, allows egress to the proxy's pods only when an egress host is granted, and to the pods of the plugin's in-cluster service only when the grant approves it (D-74). It never allows DNS. The peers are selected by the core's and the proxy's Service selectors. `ClusterFromServices` refuses a Service with no selector, a selector that would also match plugin pods (`ErrSelectorOverlap`, which would let a plugin pass for the core), or a named `targetPort`, because NetworkPolicy matches pod port numbers.

### One reconcile pass

```mermaid
flowchart TD
  start(["Reconcile openfief/NAME"]) --> exists{"Plugin exists?"}
  exists -- "no, deleted" --> drop["Remove NAME's allow-list key.<br/>Garbage collection removes the rest."]
  exists -- yes --> check["pluginFromSpec checks the current version.<br/>verify: ParseImageRef, then signature and manifest label.<br/>ValidateConfig: config against the signed schema, once verified"]
  check --> grant{"PluginGrant NAME?"}
  grant -- "none" --> nogrant["NoGrant: everything requested is pending"]
  grant -- "invalid" --> badgrant["InvalidGrant: approves nothing"]
  grant -- "valid" --> plan{"plugins.PlanRollout"}
  plan -- "current deployable,<br/>nothing pending" --> eff{"Effective: any capability granted?"}
  plan -- "current waits or is undeployable,<br/>status.deployed or lastDeployed has a version" --> eff
  plan -- "no version to run:<br/>AwaitingApproval or NotDeployable" --> teardown
  eff -- "no: NothingGranted" --> teardown
  eff -- "yes, previous version" --> prev{"previous image still verifies?"}
  prev -- no --> teardown
  prev -- yes --> build
  eff -- "yes, current version" --> build["Read core and proxy Services,<br/>Compile, BuildObjects"]
  build -- "unusable: ClusterUnavailable" --> teardown
  build --> apply["Server-side apply, owned by the Plugin:<br/>ServiceAccount, ConfigMap, NetworkPolicy, Service, then Deployment"]
  apply --> publish["Set NAME's allow-list key to the effective egress hosts"]
  nogrant --> teardown
  badgrant --> teardown
  teardown["Teardown: NetworkPolicy becomes deny-all, then delete<br/>Deployment, Service, ConfigMap, ServiceAccount"] --> unpublish["Remove NAME's allow-list key"]
  publish --> status["Write status if it changed.<br/>Requeue in 1 minute if a check was Unknown"]
  unpublish --> status
```

"Deployable" means the spec is valid, its config passes the JSON Schema of the signed manifest label, and the image check below returned `True`. `ValidateConfig` treats a missing config as `{}` and gives the schema a loader that refuses every `$ref` outside the schema itself, so a schema can't make the operator read a file or reach the network.

These cases are worth tracing:

- **No grant.** `PlanRollout` returns `RolloutNoGrant` and puts everything the manifest requests into [pending approval](../glossary.md). The operator tears down, which leaves one owned object: a deny-all NetworkPolicy. Status: `Ready=False/NoGrant`, `ApprovalRequired=True/PermissionsPending`. Deleting a grant from a running plugin takes this same path, so revocation is immediate.
- **An upgrade that requests more.** The new spec asks for an egress host the grant lacks. `NeedsApproval` returns exactly that host. Because `status.deployed` still holds the running version, the [rollout](../glossary.md) keeps it (`RolloutPrevious`), limited to what the *current* grant approves, so a narrowed grant takes effect at once. The old image must still verify. Status: `pendingApproval` lists the host and `ApprovalRequired=True`; `Ready` becomes `True/RunningPreviousVersion` once the Deployment is available. With no earlier version, nothing runs (`AwaitingApproval`).
- **Another image starts.** `status.deployed` is what the core takes for the running version, so it never names an image that isn't: an agent may trade by it ([Fiefs](fiefs.md)). Before `PluginReconciler.apply` changes the Deployment's image, `forget` empties `status.deployed` and moves the version to `status.lastDeployed`; when that write fails, the Deployment stays as it is. The new version is written once its Deployment has made a pod (`deploymentStarted`). The Deployment's strategy is `Recreate`, so no pod of the old one is left by then. Whatever fails in between, such as publishing the allow-list, the status names no running version, and `Ready` is `False`. `status.effective` stays meanwhile, so that no other instance takes the browser path or a Secret. A change that keeps the image, or a reconcile that changes nothing, empties nothing.
- **An outage while an upgrade waits.** When the Services can't be read, an object that isn't the operator's is in the way, or the signature of the version that ran can't be checked, nothing runs and `status.deployed` is empty. The operator tries again every minute, so it keeps the version that ran in `status.lastDeployed` and starts it again afterwards, by the same rules as any earlier version: its image must verify, and it gets only what the current grant approves. For any other reason to stop, such as a grant taken back or a browser path or Secret that another instance holds, it keeps nothing, and the plugin then waits for the owner's approval. `status.lastDeployed` never says that something runs. The field needs the CRD of the same release: an older one drops it, and after such an outage the plugin waits for the approval.
- **A grant that names no institutions.** A connector's institutions are approved like its hosts (D-185), and a grant whose `institutions` field is empty or missing approves none: `PluginReconciler.grant` reads the field as it is, so a version declaring an institution waits in `pendingApproval`, and one already running keeps running with none in `status.effective.institutions`, so the core accepts none of its deliveries. Every grant the CLI writes for a connector names its institutions.
- **A tag-referenced image.** `repo:1.0` alone fails the CRD pattern, so the API server refuses the write and the operator never sees it. `repo:1.0@sha256:…` passes the pattern, but `plugins.ParseImageRef` refuses a tag next to a digest. The current version is then invalid: `SignatureVerified=False/InvalidImage` and `ApprovalRequired=Unknown/InvalidSpec`. As with an upgrade, an earlier verified version keeps running if there is one; otherwise nothing runs and `Ready=False/InvalidSpec`.

`Ready`'s reason gives the first cause: `Running`, `RunningPreviousVersion`, `Progressing` (Deployment not yet available), `NoGrant`, `InvalidGrant`, `InvalidPreviousVersion`, `BrowserPathHeld`, `SecretHeld`, `NameTaken`, `ClusterUnavailable`, `AwaitingApproval`, `NothingGranted`, `InvalidSpec`, `InvalidConfig` or `SignatureNotVerified` ([status.go](../../internal/plugins/operator/status.go)). Messages are capped at 1024 bytes.

**`UpToDate`** (D-308) says whether what the `Plugin` asks for is what runs, which `Ready` doesn't: the old version stays ready while a new one is refused or waits. It is `True/Running` only when the rollout runs the current spec and its Deployment is available. While it does but the pod isn't available, it is `False/RollingOut`, or `False/ProgressDeadlineExceeded` once the Deployment gives up, which is how an image the kubelet can't pull shows: the operator reads no pods. Otherwise it is `False` with what keeps the current spec from running: `Ready`'s reason, the signature's own reason in place of `SignatureNotVerified`, or `AwaitingApproval` while an earlier version runs. A refused change of the config alone is `False` too, although the image is the same. A reader takes the condition as `Unknown` when it is absent or its `observedGeneration` isn't the `Plugin`'s generation, as `openfief plugin list` does. `kubectl get plugins` shows it as `Up to date`.

**An extra CA bundle.** The operator never reads an instance's CA bundle Secret, `<instance>--ca-bundle`: its Role reads no Secret (D-15, D-29), and the bundle is no exception. Instead the owner's CLI, `openfief plugin ca-bundle set <instance> <pem-file>`, checks the file, writes the Secret and stamps the SHA-256 of what it holds on the `Plugin` as `spec.caBundleSha256` ([Plugins](plugins.md#installing-with-the-cli)). The operator copies that stamp to the pod template (above), so a rotation rolls the pod, and reads the `CABundleMissing` condition from the spec alone (`plugins.CABundleStateOf`):

| `CABundleMissing` | Reason | When | What to do |
|---|---|---|---|
| `True` | `ChecksumNotStamped` | `spec.extraCa` is set and no `spec.caBundleSha256` is, so no bundle was set and the plugin likely trusts only the system's roots | run `openfief plugin ca-bundle set <instance> <pem-file>`, or apply what its `--export` writes |
| `False` | `ChecksumStamped` | a checksum is stamped | nothing |
| absent | | `spec.extraCa` isn't set | nothing |

The condition is informational: whatever it says, the plugin runs, and nothing waits for the Secret, which stays optional. Since the operator doesn't read the Secret, a stamp that doesn't match it, such as one a GitOps owner forgot to update, shows only as the plugin's TLS failures, and a Secret changed without a new stamp reaches the plugin only when it next restarts. Nothing is reconciled on a timer for it.

**One browser view (D-114).** A version that would run with a browser path, whatever applied it, runs only while no other instance holds one: `oneBrowserView` lists the Plugins, counts as holding one each that is not being deleted and whose status records a deployed version with an effective browser path, and asks `plugins.MayHoldBrowserPath`. A plugin that holds none yet yields; of two that both hold one, such as two applied at once, the older Plugin, by creation time and then by name, keeps it and the other stops (D-125). A refused plugin is torn down like any plugin that must not run, with `Ready=False/BrowserPathHeld` and a message naming the holder. Every change to a Plugin reconciles the other Plugins that declare a browser path, so the refused one starts once the holder is gone.

**One instance per Secret (D-89, D-182).** Secret names join the instance and the role with `--`, which neither may hold: the `Plugin` and `PluginGrant` CRDs refuse a name with two hyphens in a row, the `Plugin` CRD a Secret role with them, and `plugins.Plugin.Validate` and `Grant.Validate` say `ErrSecretNameSeparator`. So instance `ibkr-flex` with role `token` mounts `ibkr-flex--token` and instance `ibkr` with role `flex-token` mounts `ibkr--flex-token`, and no two instances name one Secret. A second layer stays behind that rule, for a Plugin applied before it: `ownSecrets`, like `oneBrowserView`, lists the Plugins, counts as mounting each Secret a Plugin's status records as effective for a deployed version, while it is not being deleted, and asks `plugins.MayMountSecrets`: a version that would mount a Secret another instance mounts doesn't run, unless it mounts that Secret too and is the older Plugin, and says `Ready=False/SecretHeld` with a message naming the Secret and its holder. Every change to a Plugin reconciles the other Plugins that declare a browser path or a Secret, so the refused one starts once the holder is gone. `GrantReconciler` separately sets each `PluginGrant`'s `Valid` condition.

### The signature and manifest check

```mermaid
flowchart TD
  call(["verify: image and declared manifest"]) --> parse{"ParseImageRef"}
  parse -- "fails" --> invalid["False: InvalidImage"]
  parse -- ok --> cached{"signed image cached by digest?"}
  cached -- yes --> decide
  cached -- no --> refs["cosign.Verifier.Inspect: list referrers,<br/>read up to 32 Sigstore bundles"]
  refs -- "registry error" --> unknown["Unknown: RegistryUnavailable,<br/>reconcile again in 1 minute"]
  refs --> each["sigstore-go checks each bundle: the image digest, the cosign sign predicate;<br/>keyless: Fulcio chain, SCT, Rekor entry, timestamp, signer identity with its source repository and ref;<br/>key: an owner's or publisher's public key"]
  each -- "none verifies" --> other["name the signers of valid signatures by signers the policy doesn't hold:<br/>keyless: every check but the identity, then subject, issuer, source repository and ref;<br/>key: a cosign sign statement over the digest, then the key hint's fingerprint"]
  other --> decide
  each -- "some verify" --> label["Read the io.openfief.plugin.manifest label;<br/>every platform image must carry the same one"]
  label -- "missing or invalid" --> badlabel["False: InvalidManifestLabel"]
  label --> keep["cache the signed image"] --> decide{"TrustPolicy.Decide"}
  decide -- "no signature at all" --> unsigned["False: Unsigned"]
  decide -- "only untrusted signers" --> untrusted["False: UntrustedSigner,<br/>status.untrustedSigners names them"]
  decide -- "label is not spec.manifest,<br/>its config schema aside when absent" --> mismatch["False: ManifestMismatch"]
  decide -- "catalog pins the digest,<br/>its publisher signed" --> verified["True: Verified"]
  decide -- "another trusted signer" --> signed["True: SignedByTrustedSigner"]
```

`PolicyVerifier` ([verify.go](../../internal/plugins/operator/verify.go)) turns the outcome into the `SignatureVerified` condition, so the status tells a [verified plugin](../glossary.md) from one only signed by a trusted signer (D-56). The `Verification` carries the signed label's config schema, and `spec.config` is checked against that one, never against a copy in the `Plugin`, which may leave it out (D-308). It runs for the current spec with its manifest, and again for the previous version with that version's manifest when the previous version would keep running. While the current spec's condition is `True`, `status.signature` also names who signed: `trust` (`Verified` or `Unverified`), the signer's kind (`OpenFiefCI`, `Publisher` or `Owner`) and its name, such as `openfief-ci` or a name from `signers.json`. The core reads it, with the condition, to show each instance's trust in the [read API](read-api.md) and the [built-in UI](ui.md) (D-56); the condition's reason alone can't tell OpenFief's CI from an owner's signer. It is absent while the condition isn't `True`. When a reconcile newly refuses the current image, because `SignatureVerified` turns `False`, or stays `False` for another reason or a new generation, the operator also records a `Warning` event on the `Plugin` with the condition's reason and message and the action `VerifySignature` (`newlyRefused` in [reconciler.go](../../internal/plugins/operator/reconciler.go)), so `kubectl describe plugin` says why nothing runs; reconciles of the same refusal record no more.

An image signed only by signers the operator doesn't trust is refused apart from an unsigned one, as `UntrustedSigner`, and the status names who signed it, so the owner can trust that signer (D-45) or recognise a forgery (D-169). The cosign adapter (`untrustedSigner` in [verifier.go](../../internal/plugins/cosign/verifier.go)) names a bundle that no trusted signer's check accepted only when it is itself a valid `cosign sign` signature over the image digest. A keyless bundle must pass every check a trusted one does against the same trust root, the Fulcio chain, the SCT, the Rekor entry and the timestamp, all but the certificate identity, and is named by its certificate's subject and issuer, with the source repository and ref when the certificate has them, as `<subject> (issuer <issuer>, source <repository>, ref <ref>)`, so a signature by OpenFief's reusable workflow called from another repository reads differently from OpenFief's own. A bundle signed with a key can't be checked without that key, which the bundle doesn't carry, only its hint: the base64 SHA-256 of the key's DER form, as sigstore-go and cosign write it. So the adapter checks that its DSSE statement is a `cosign sign` statement about this digest and names the key by that fingerprint, as `public key sha256:<hex>`, the form `SignerIdentity.String` gives a trusted key, so the owner can compare it with the keys in `signers.json`. A bundle whose hint names a key the operator trusts has already failed that key's check, so it names nothing. `Decide` returns an `UntrustedSignerError` listing each signer once, which the condition's message carries, and `PolicyVerifier` copies the list into `status.untrustedSigners`, at most 32, each cut like a message. The `UntrustedSigner` refusal never adds to what is deployed: the trusted signatures alone decide, and the manifest label is still read only from an image a trusted signer signed. The CLI's `plugin install` refuses the same way, and `plugin list` and the built-in UI's plugins page show the signers (see [Plugins](plugins.md)). The manifest label is compared as sets with `spec.manifest` (`Manifest.Equal`), and it is read only from an image a trusted signer signed (D-42). Its signature covers the image config, and so the label.

`cmd/operator` builds the trust policy once at start ([main.go](../../cmd/operator/main.go)). It holds OpenFief's CI (keyless, GitHub Actions, the `images.yml` workflow on `main`, run from `arkadiuss/openfief` at `refs/heads/main`), each publisher in the embedded catalog, and the owner's signers from `signers.json` in the optional ConfigMap `openfief-trusted-signers`, mounted at `/etc/openfief/trust`. Every GitHub-issued identity among them, a publisher's or the owner's, pins its source repository and ref as the CI's does (D-187). A missing file adds no signer; an invalid one, such as one naming a GitHub signer by its subject alone, stops the operator; a change needs a restart. No flag skips the check (D-57). The registry is read anonymously, so plugin images must be public, and the operator needs HTTPS egress to every registry plugins come from and the blob storage it redirects to.

A signed image is cached by digest, at most 256 and emptied when full, so a reconcile doesn't refetch it and a running plugin stays verified through a registry outage while the operator keeps running. An unsigned or unreadable image is never cached. `UnimplementedVerifier` (`Unknown: NotImplemented`) is still there for tests; the binary always wires `PolicyVerifier`.

### What triggers a reconcile

`SetupWithManager` ([setup.go](../../internal/plugins/operator/setup.go)) runs `PluginReconciler` on changes to a `Plugin` and to the five objects it owns, so a hand edit to one of them is followed by a re-apply of the operator's fields. A `PluginGrant` maps to the `Plugin` of the same name. A change to the core's or the proxy's Service, or to the allow-list ConfigMap, reconciles every `Plugin`. A change to any `Plugin` also reconciles every other `Plugin` that declares a browser path (D-114). Requests outside `openfief` are ignored. Nothing watches Secrets, which the operator can't read: a new CA bundle reaches it as a change to the `Plugin`'s stamp. A `Plugin` whose image or in-cluster service couldn't be read is reconciled again every minute.

### The egress allow-list hand-off

The operator compiles each running plugin's effective egress hosts into the [egress allow-list](../glossary.md) and writes them to the `openfief-egress-allowlist` ConfigMap (D-32). A running plugin with no egress gets an empty value, meaning "none"; a plugin that doesn't run has no key. On the proxy's side, `kube.WatchAllowLists` follows that one ConfigMap with an informer and swaps the decoded lists in atomically. It fails closed: while the ConfigMap is missing or doesn't decode, no plugin has a list. `kube.TokenReviewer` asks the TokenReview API whether a token is valid for the audience it was built with and returns its username. `cmd/egress-proxy` builds it for `openfief-egress`, so a plugin's core token is refused there, and wraps it in `app.NewCachingTokenReviewer`, which caches accepted reviews for at most five minutes and never past the token's expiry. The proxy's own behavior is documented with the egress proxy. For the egress audit, `kube.EgressProxyLog` reads every egress proxy pod's log and `kube.GrantedEgress` every grant's hosts, by instance ([Egress](egress.md#auditing-the-log)).

### A plugin installed again

The core and the egress proxy know a plugin by its ServiceAccount's name, which the next one installed under that name shares. Kubernetes collects a deleted `Plugin`'s objects in the background, so another may be there before they are gone, and applying its objects over them would make them its own as they are, tokens and running pods included. So before it applies anything the operator deletes the Deployment and the ServiceAccount of that name which it made for an earlier `Plugin` (`removeLeft`, [reinstall.go](../../internal/plugins/operator/reinstall.go)). Deleting a ServiceAccount invalidates its tokens, but the API server remembers for about ten seconds that one was good; on its plugin port [the core](identity.md#in-the-core) refuses it during those too, since it was issued before the new `Plugin` was created. While something keeps the old ServiceAccount from going, the new plugin doesn't run.

The operator knows what it made by its labels: `app.kubernetes.io/managed-by: openfief-operator` and `openfief.io/plugin` with the plugin's name. A Deployment or ServiceAccount of the plugin's name without them is somebody else's. The operator never deletes one, not even when the plugin is stopped, and runs nothing beside it: the plugin says `Ready=False/NameTaken` with the object's name. Rename or delete that object, and the operator starts the plugin within a minute, in the version that ran before if an upgrade still waits for its approval. Only these two kinds block a plugin, since they decide what runs and under which identity. A NetworkPolicy, Service or ConfigMap of the plugin's name is applied over whoever made it, and is the plugin's from then on.

A token issued in the very second the new `Plugin` was created passes that check, since both times are in whole seconds. Refusing it would hit the new plugin's own first token, and a refused plugin gets no other for most of an hour: the kubelet renews a token by its age, not because it was refused. What is left is a token of the old plugin from that one second, for the ten seconds the API server remembers it. And if the kubelet renews the token of an old pod while that is still shutting down, it gets one of the new ServiceAccount, which passes until the pod is gone. The egress proxy doesn't compare the times: it relies on the operator, and may let an old token through for the up to five minutes it caches a review.

**When a clock was ahead.** The times compared are the API server's. If its clock was ahead when the plugin was installed and was set right since, every token the plugin gets is refused until that time has passed, and the core logs `a plugin's token is refused: it was issued before the plugin was installed`. Compare `metadata.creationTimestamp` of the `Plugin` with the clock. Wait until it has passed and delete the plugin's pod, so that its new one gets a new token. If it is far ahead, uninstall the plugin and install it again.

**Releases up to `2026.11.0-alpha.3` have this flaw.** There, a plugin that was uninstalled could pass as the next one installed under the same name, if that one was installed before Kubernetes had collected the old one's objects, usually a matter of seconds. Until its pod was gone, it could reach the hosts the new plugin's grant allows and, where the new one had the `view` capability, read from the core what the new one may read. That was usually over within a minute, as the new version replaced the pod. If you installed the same version again, the old pod may have stayed and still run as the new plugin. Only someone who runs a plugin whose code they don't trust, or whose pod was taken over, and who replaced it by another under the same name was exposed. With those releases, wait until the old plugin's pod and ServiceAccount are gone before you install another under its name. If you replaced a plugin that way because you no longer trusted it or its pod, uninstall it, wait until its pod and ServiceAccount are gone, and install it again. Upgrading OpenFief alone doesn't replace that pod.

### Publishing the signing keys for plugins

Only the core may call a plugin, and it proves that with a ServiceAccount token whose audience is the plugin instance (D-59). The SDK checks that token's signature itself, because a plugin can't reach the Kubernetes API for a TokenReview. It needs the cluster's public signing keys and its token issuer, and the operator publishes them.

`SigningKeysPublisher` ([signingkeys.go](../../internal/plugins/operator/signingkeys.go)) reads them with `IssuerDiscovery` from the API server's ServiceAccount issuer discovery endpoints: the issuer from `/.well-known/openid-configuration` and the keys from `/openid/v1/jwks`. It reads the keys from the API server itself, never from the `jwks_uri` the configuration names, which may be an address the operator can't reach. `plugins.ParseSigningKeys` accepts only RSA and EC public keys with key IDs, and the publisher server-side applies them as the ConfigMap `openfief-sa-jwks` (keys `jwks.json` and `issuer`), with its own field manager, `openfief-operator/signing-keys`. It runs once at start, every `--signing-keys-refresh` (ten minutes by default) so a rotated key reaches plugins, and on every change to that ConfigMap, so an edited or deleted one is put back. If the keys can't be read, the published ones stay.

Every plugin pod mounts that ConfigMap read-only at `/var/run/secrets/openfief-sa-jwks`, and its environment names the instance (`OPENFIEF_INSTANCE`), the core's username (`OPENFIEF_CORE_SUBJECT`, from `--core-service-account`, `system:serviceaccount:openfief:openfief-core` by default) and the mount (`OPENFIEF_SA_JWKS_DIR`). The mount isn't optional: until the ConfigMap exists, a plugin pod doesn't start.

The discovery endpoints are non-resource URLs, which no namespaced Role can grant. Kubernetes' default RBAC binds the ClusterRole `system:service-account-issuer-discovery`, which allows reading both, to the group `system:serviceaccounts`, so the operator reads them as any ServiceAccount does and keeps its Role-only footprint (D-15). A cluster that removed that binding has to bind the ClusterRole to `openfief/openfief-operator`; until then plugins get no keys.

### What runs in the openfief namespace

```mermaid
flowchart LR
  api@{ icon: "fief:cluster", form: "square", label: "Kubernetes API server", pos: "b", h: 40 }
  ext@{ icon: "fief:globe", form: "square", label: "External hosts", pos: "b", h: 40 }
  reg@{ icon: "fief:image", form: "square", label: "Container registries", pos: "b", h: 40 }
  subgraph ns["namespace openfief, Pod Security restricted"]
    op@{ icon: "fief:operator", form: "square", label: "openfief-operator<br/>Role in openfief only", pos: "b", h: 40 }
    ts[/"ConfigMap openfief-trusted-signers, optional"/]
    al[/"ConfigMap openfief-egress-allowlist"/]
    jwks[/"ConfigMap openfief-sa-jwks"/]
    proxy@{ icon: "fief:egress", form: "square", label: "egress-proxy<br/>Service port 4750", pos: "b", h: 40 }
    core@{ icon: "fief:gate", form: "square", label: "openfief-core<br/>Service port connect", pos: "b", h: 40 }
    subgraph one["per Plugin NAME"]
      np@{ icon: "fief:wall", form: "square", label: "NetworkPolicy plugin-NAME", pos: "b", h: 40 }
      pod@{ icon: "fief:connector", form: "square", label: "plugin pod<br/>ServiceAccount plugin-NAME,<br/>no API token", pos: "b", h: 40 }
    end
  end
  op -- "watch Plugin, PluginGrant; apply objects" --> api
  op -- "one key per running plugin" --> al
  op -- "issuer and public keys from issuer discovery" --> jwks
  jwks -. "mounted read-only" .-> pod
  ts -. "mounted, read at start" .-> op
  op -- "referrers, bundles, image config; anonymous HTTPS" --> reg
  proxy -- "watch, Role limited to this ConfigMap" --> al
  proxy -- "TokenReview, ClusterRole create only" --> api
  core -- "Connect RPC on the plugin port" --> pod
  pod -- "Connect RPC to the core" --> core
  pod -- "HTTP CONNECT with the openfief-egress token,<br/>only with granted egress" --> proxy
  proxy -- "allow-listed hostnames only" --> ext
  np -. "selects" .-> pod
  pod -- "DNS, API server, other pods, direct internet" --x denied["denied"]
```

Only plugin pods get NetworkPolicies from the operator. The core's install manifest, [deploy/core](../../deploy/core/kustomization.yaml), gives the core its own, which admits plugin pods to its plugin port, 8081, alone (D-115); the install manifests give none to the operator or the proxy. The operator's flags name the core's Service (`--core-service=openfief-core`, `--core-port=connect`, which `deploy/core` serves on 8081), and until that Service exists, any plugin that would run gets `ClusterUnavailable`.

Install order ([deploy/crds/kustomization.yaml](../../deploy/crds/kustomization.yaml), [deploy/operator/kustomization.yaml](../../deploy/operator/kustomization.yaml)): a cluster admin runs `kubectl apply -k deploy/crds`, which creates the `openfief` namespace with `pod-security.kubernetes.io/enforce: restricted`, its LimitRange `openfief-defaults` and both CRDs. The [LimitRange](../../deploy/crds/limitrange.yaml) gives every container in the namespace that sets none of its own a request of 50m CPU and 64Mi and a memory limit of 1Gi: a backstop for a pod applied some other way. A LimitRange applies to every container of its namespace, with no selector, so it can't size plugin pods alone; the database's Cluster ([deploy/database](../../deploy/database/openfief-db.yaml)) therefore sets its own: 100m CPU and 256Mi requested, 1Gi of memory at most, which the owner sizes ([Install a release](../guides/install.md)). It sets no default CPU limit, since CPU is only throttled. The operator, the egress proxy and the core set their own requests and memory limits, and plugin pods get theirs from the operator. Then `kubectl apply -k deploy/operator` installs the operator, after an overlay pins its image by digest. Its [role.yaml](../../deploy/operator/role.yaml) is generated from the `+kubebuilder:rbac` markers in [reconciler.go](../../internal/plugins/operator/reconciler.go): read `plugins` and `plugingrants`; update their status; update `plugins/finalizers`, which owner references with `blockOwnerDeletion` need; full control of ServiceAccounts, ConfigMaps, Services, Deployments and NetworkPolicies; create and patch events, in both the core and the `events.k8s.io` API groups; manage Leases for leader election. All of it is limited to `openfief`, but within the namespace it isn't limited to the operator's own objects: Kubernetes RBAC can't restrict `create` by name.

### Tracing

With tracing on ([Send traces to a collector](../guides/tracing.md)), the operator runs each reconcile of a Plugin, a PluginGrant or the signing keys in a span `operator.reconcile` that names the controller and nothing about the object, and wraps a failed reconcile's error with the controller's name. `cmd/operator` starts the tracing from the standard OpenTelemetry variables and sends the spans still buffered when it stops. The operator gives plugins none of those variables; D-172's plugin spans sent through the core aren't built yet ([Send traces to a collector](../guides/tracing.md#not-built-yet)).

## Decisions

- **D-10**: Kubernetes-oriented; the operator is a controller-runtime manager.
- **D-11**: manifest compiled into NetworkPolicy, Secret mounts, RBAC and allow-list. The config is also checked against the manifest's JSON Schema.
- **D-13**: an operator manages plugins through a `Plugin` resource.
- **D-15**: Role in `openfief` only; CRDs installed by a cluster admin.
- **D-16**: requested and approved permissions split; only both enforced; upgrades wait.
- **D-17**: images pinned by digest and verified with cosign bundles. Digest pinning is in the CRD pattern and `ParseImageRef`; signatures are checked with sigstore-go.
- **D-27**: projected token with audience `openfief-core` mounted in every plugin.
- **D-28**: no Ingress; plugins get ClusterIP Services only.
- **D-29**: Secrets are the owner's; the operator only mounts them.
- **D-32**: allow-list, NetworkPolicy to the core and proxy only (and the one in-cluster service D-74 allows), no DNS, `HTTPS_PROXY` by ClusterIP. **Difference:** D-32 says the operator compiles each grant's hostnames; the code publishes the effective hosts, the intersection of manifest and grant. That's narrower and matches D-16.
- **D-42**: manifest in a signed image label, matched against `spec.manifest`.
- **D-43, D-44, D-88**: embedded catalog; a pinned digest signed by its publisher is `Verified`. Each release adds its first-party plugins; until the first one, the catalog is empty.
- **D-45**: three kinds of trusted signer; the owner's come from a ConfigMap.
- **D-74**: an in-cluster service the manifest asks for, the owner picks and the grant approves: an egress rule to its pods on its pod port and its ClusterIP in `OPENFIEF_CLUSTER_SERVICE_ADDRESS`, outside the proxy. The operator reads the Service through a Role the owner's install creates in that namespace, so its own Role stays in `openfief` (see [Implementation questions](../implementation-questions.md)).
- **D-48, D-89**: each `Plugin` name is an instance with its own ServiceAccount, config, grant, allow-list key and Secrets. `spec.manifest.secrets` names each Secret by `role`; the pod mounts the Secret `<instance>--<role>`, and the grant's `secrets` names it in full. Neither a `Plugin`'s name nor a role may hold `--`, which the CRDs check, so a Secret's name reads only one way.
- **D-189**: every plugin container gets `GOMEMLIMIT`, nine tenths of its memory limit (`GoMemLimit`).
- **D-55**: `Plugin` and `PluginGrant` are the only custom resources; no money.
- **D-56**: the operator verifies every image itself against a bundled trust root, and the status says `Verified` or `SignedByTrustedSigner`, and `status.signature` names the signer and its kind. "Offline" means no Sigstore service; the image's registry must still be reachable, at least once per digest while the operator runs. The read API lists it and the built-in UI shows it ([Read API](read-api.md#installed-plugins-and-removed-instances)).
- **D-57**: nothing deploys without a `True` verification; no flag or setting overrides it.
- **D-58**: **partly.** Deleting a `Plugin` removes its workload (by garbage collection) and its allow-list key. The operator never deletes a `PluginGrant` or a Secret; `openfief plugin uninstall` deletes them ([Plugins](plugins.md#installing-with-the-cli)). The core marks the ledger data of a removed instance when it reads it: an instance with no `Plugin` left is removed ([Read API](read-api.md#installed-plugins-and-removed-instances)).
- **D-81**: the operator only carries the browser path: `spec.manifest.browserPath`, the grant's `browserPaths`, and the effective one in the status. It compiles nothing new for it: the plugin's NetworkPolicy still admits the core alone, and the core proxies browsers to the plugin ([Built-in UI](ui.md#the-front-door)). The demo's Traefik has no way to the UI any more.
- **D-92**: the core's NetworkPolicy, not the operator's, allows the Kubernetes API on port 6443 at any address; [Architecture](../architecture.md) explains the risk and how to narrow it.
- **D-59**: the NetworkPolicy admits ingress only from the core, and the operator publishes the cluster's token-signing public keys in `openfief-sa-jwks`, with which the SDK verifies the core's per-instance TokenRequest tokens.
- **D-63**: separate `openfief-egress` token, checked by TokenReview and cached. The operator projects it only for plugins with granted egress; `kube.AllowLists` swaps allow-lists atomically and fails closed.

## Verification

| Behavior | Tests | kibi |
|---|---|---|
| No grant: nothing runs, everything pending, deny-all NetworkPolicy | `TestReconcile/plugin_without_a_grant_runs_nothing` in [reconciler_test.go](../../internal/plugins/operator/reconciler_test.go); `TestPlanRollout` in [rollout_test.go](../../internal/plugins/rollout_test.go) | REQ-operator-runs-only-granted, REQ-plugins-rollout-no-grant |
| Upgrade requesting more keeps the old version; approval rolls out the new one | `TestReconcile/granted_plugin_runs,_and_an_upgrade_waits_for_approval`; `TestPlanRollout` | REQ-operator-upgrade-status, REQ-plugins-rollout-upgrade-waits |
| Deleting the grant tears the plugin down | `TestReconcile/revoking_the_grant_removes_the_plugin` | REQ-operator-runs-only-granted |
| A Secret the manifest marks optional is an optional volume, so the pod starts without it; a required one stays required, and both survive the CLI's `Plugin` round trip | [optional_secret_test.go](../../internal/plugins/operator/optional_secret_test.go): `TestBuildObjectsOptionalSecret`; [kube/optional_secret_test.go](../../internal/plugins/kube/optional_secret_test.go): `TestInstancesKeepOptionalSecret` | REQ-plugins-optional-secret-mount |
| An instance that expects a CA bundle runs with no checksum stamped, with `CABundleMissing=True/ChecksumNotStamped`; a Secret created without a stamp changes nothing, since the operator never reads it; a stamp turns it `False/ChecksumStamped` and is copied to the pod template, a new stamp changes it and clearing it removes it; nothing is reconciled again on a timer; an instance expecting none neither mounts nor reports it | `TestReconcile/an_expected_CA_bundle_is_reported_from_the_spec_and_its_stamp_rolls_the_pod` in [ca_bundle_test.go](../../internal/plugins/operator/ca_bundle_test.go); `TestStampCABundle` | REQ-operator-ca-bundle-missing-condition, REQ-operator-ca-bundle-rolls-pod |
| `spec.extraCa` and `spec.caBundleSha256` survive the CLI's `Plugin` round trip | `TestInstancesKeepExtraCA` in [kube/optional_secret_test.go](../../internal/plugins/kube/optional_secret_test.go); `TestInstancesKeepCABundleStamp` in [kube/cabundle_test.go](../../internal/plugins/kube/cabundle_test.go) | REQ-plugins-extra-ca-setting, REQ-plugins-cli-ca-bundle-set |
| A second view with a browser path, applied with its own grant, runs nothing and says `BrowserPathHeld` while the first keeps running; once the first is gone it runs | `TestReconcile/a_second_view_with_a_browser_path_does_not_run` in [browser_view_test.go](../../internal/plugins/operator/browser_view_test.go); `TestMayHoldBrowserPath` | REQ-operator-refuses-second-browser-view |
| A version that would mount a Secret another instance mounts doesn't run, unless it mounts it too and is the older Plugin, and the refusal names the Secret and its holder | `TestMayMountSecrets` in [secret_holder_test.go](../../internal/plugins/secret_holder_test.go) | REQ-plugins-secret-names-never-shared |
| A signed image with a matching label runs as `SignedByTrustedSigner`; a different label is refused | `TestReconcile/signature_checks_run_through_the_trust_policy` | REQ-plugins-manifest-label-match, REQ-plugins-trusted-signers-only |
| An image not verified is never deployed, and an `Unknown` check is retried | `TestReconcile/unverified_image_is_never_deployed`, `TestReconcile/an_image_that_could_not_be_checked_is_checked_again` | REQ-operator-signature-required |
| A refused signature is one `Warning` event, however often the `Plugin` is reconciled; a verified image records none; a later refusal records another | `TestReconcile/a_refused_signature_is_recorded_once_as_a_warning_event` | REQ-operator-signature-refusal-event |
| Outcomes map to condition reasons; signed images are cached, unsigned ones never | `TestPolicyVerifier`, `TestPolicyVerifierCache`, `TestUnimplementedVerifier` in [verify_test.go](../../internal/plugins/operator/verify_test.go) | REQ-plugins-verified-status |
| Bundles verified: Referrers API and tag, image indexes, owner keys and patterns, an owner identity pinned to its source repository and ref; refused: forks, OpenFief's reusable workflow called from another repository or ref or with no source at all, wrong issuer, wrong digest, attestations, expired or foreign certificates, missing SCT, missing or tampered labels. GitHub Actions certificates with Fulcio's source repository extensions come from a test CA the virtual Sigstore's log and timestamps vouch for | `TestInspect` (30 cases), `TestProductionVerifierRequiresSCT`, `TestInspectUnreachableRegistry`, `TestTrustedRoot` in [verifier_test.go](../../internal/plugins/cosign/verifier_test.go) | REQ-plugins-cosign-bundle-verification, REQ-plugins-bundled-trust-root, REQ-plugins-signer-source-pinned |
| Trust decisions and the operator's trust configuration | `TestTrustPolicyDecide` in [trust_test.go](../../internal/plugins/trust_test.go); `TestTrustPolicy`, `TestImageVerifier`, `TestParseFlagsTrustedSigners` in [main_test.go](../../cmd/operator/main_test.go) | REQ-plugins-trust-decision, REQ-operator-trust-config |
| Config checked against its schema, which loads nothing | `TestValidateConfig` in [config_test.go](../../internal/plugins/operator/config_test.go); `TestReconcile/config_its_schema_rejects_is_never_deployed` | REQ-operator-config-schema |
| The signed schema is the one checked, with or without a copy in the `Plugin` | `TestReconcile/the_config_is_checked_against_the_signed_schema,_with_or_without_a_copy`; `TestDecideDeclaredSchema` in [declared_schema_test.go](../../internal/plugins/declared_schema_test.go) | REQ-plugins-signed-config-schema |
| Invalid grant marked and enforced as no grant | `TestReconcile/invalid_grant_is_marked_and_enforced_as_no_grant` | REQ-operator-grant-validity |
| Allow-list key set while running, removed after deletion | the upgrade subtest; `TestDeletedPluginLeavesTheAllowList`; `TestAllowListConfigMap` | REQ-operator-allow-list-publish |
| A plugin installed again before the one of its name was collected gets a ServiceAccount and a Deployment of its own, waits for the old ServiceAccount to go, and no token of the old one passes; once it runs it keeps them | `TestReconcile/a_plugin_installed_again_takes_nothing_over` ([reinstall_test.go](../../internal/plugins/operator/reinstall_test.go)); on kind and k3d, with the garbage collector and a pod that is still shutting down, `TestReplacedPluginsTokensAreRefused` ([replacedplugin_test.go](../../test/e2e/replacedplugin_test.go)) | REQ-operator-installed-again |
| A version that ran starts again once an outage has passed, while its upgrade waits for approval; a grant taken back meanwhile leaves nothing to start | `TestReconcile/a_version_that_ran_starts_again_after_an_outage_while_an_upgrade_waits` ([runsagain_test.go](../../internal/plugins/operator/runsagain_test.go)) | REQ-operator-runs-again-after-outage |
| Exact objects for a workload | `TestBuildObjects`, `TestDenyAllNetworkPolicy` in [objects_test.go](../../internal/plugins/operator/objects_test.go) | REQ-operator-workload-objects |
| Peers only from usable Services | `TestClusterFromServices` in [cluster_test.go](../../internal/plugins/operator/cluster_test.go), `TestBuildObjectsRefuses` | REQ-operator-cluster-peers |
| A granted in-cluster service: an egress rule to its pods on its pod port, its ClusterIP in the environment, nothing through the proxy; not approved, it waits; a Service that can't be read runs nothing and is retried | `TestClusterWithClusterService`, `TestReconcileClusterService` in [cluster_service_test.go](../../internal/plugins/operator/cluster_service_test.go) | REQ-operator-in-cluster-service-route, REQ-operator-in-cluster-service-reads-service |
| The CLI's Role and RoleBinding let the operator get that one Service; install creates and uninstall deletes them; the ingress rule admits the instance's pods | `TestServiceAccess`, `TestInstancesClusterService`, `TestIngressRule`, `TestInstancesCreateDeleteServiceAccess` in [clusterservice_test.go](../../internal/plugins/kube/clusterservice_test.go) | REQ-plugins-cli-in-cluster-service-access, REQ-plugins-cli-in-cluster-ingress-rule |
| Image references by digest only | `TestParseImageRef` in [image_test.go](../../internal/plugins/image_test.go) | REQ-plugins-image-digest-only |
| No ClusterRole for the operator; no Ingress in the install bases `crds`, `operator`, `egress-proxy`, `core` (`deploy/demo` is excluded) | `TestManifests` in [manifests_test.go](../../internal/plugins/operator/manifests_test.go) | TEST-operator-manifests (D-15, D-28) |
| Every plugin container gets `GOMEMLIMIT`, nine tenths of its memory limit in bytes, rounded down, and none without a limit | `TestGoMemLimit`, `TestBuildObjects` in [objects_test.go](../../internal/plugins/operator/objects_test.go) | REQ-operator-plugin-gomemlimit |
| The API server refuses a `Plugin` or `PluginGrant` whose name holds `--`, and a Secret role that does; an instance and a role that once spelled another instance's Secret now run beside it | `TestReconcile/an_instance_never_mounts_another's_Secret` ([shared_secret_test.go](../../internal/plugins/operator/shared_secret_test.go)) | REQ-plugins-no-double-hyphen-in-instance-or-role, REQ-operator-instance-secret-names-double-hyphen |
| Every plugin container requests 50m CPU and 64Mi and is limited to 500m and 256Mi; `deploy/crds` applies the namespace's LimitRange with its default requests and memory limit | `TestBuildObjects` in [objects_test.go](../../internal/plugins/operator/objects_test.go); `TestNamespaceLimitRange` in [manifests_test.go](../../internal/plugins/operator/manifests_test.go) | REQ-operator-plugin-resources, REQ-operator-namespace-limit-range |
| Egress token only with granted egress; core token always | `TestBuildObjects`; `TestReconcile/granted_plugin_without_egress_gets_only_the_core_token` and the upgrade subtest, which read both tokens from the Deployment | REQ-plugins-egress-token-projected |
| Proxy side: `openfief-egress` only (a core-only token is refused), ConfigMap followed fail-closed | `TestTokenReviewerReviewToken`, `TestWatchAllowLists*` in [kube_test.go](../../internal/plugins/kube/kube_test.go) | REQ-plugins-egress-proxy-identifies-plugin, REQ-plugins-egress-allow-lists-fail-closed |
| Accepted reviews cached, bounded, refused ones never | `TestCachingTokenReviewer*` in [tokencache_test.go](../../internal/plugins/app/tokencache_test.go) | REQ-plugins-egress-token-review-cache |
| The operator's ServiceAccount reads issuer discovery with default RBAC; the keys are published, restored after deletion and kept when the source fails; the core's TokenRequest tokens verify with the SDK from the ConfigMap alone | `TestSigningKeys`, `TestSigningKeysPublisherRuns` in [signingkeys_test.go](../../internal/plugins/operator/signingkeys_test.go) | REQ-plugins-signing-keys-published, REQ-sdk-go-jwks-verifier |
| Every plugin pod mounts the signing keys and gets its instance name and the core's username | `TestBuildObjects` | REQ-plugins-workload-core-auth |
| On kind and k3d, the operator deploys `nbp-fx` from the suite's registry, signed with a key made for the run and trusted through `openfief-trusted-signers`: `SignatureVerified` is `SignedByTrustedSigner` and `status.signature` names the owner's signer; the pod has its own ServiceAccount without an API token, the restricted security context and only the `openfief-core` and `openfief-egress` tokens; it expects an extra CA bundle and, applied without the CLI, has no checksum stamped, so `CABundleMissing` is `True/ChecksumNotStamped` while it runs; the core syncs it while the client and outsider pods can't connect; the allow-list holds only the host both manifest and grant name; deleting the `Plugin` removes the workload and the allow-list key | `TestOperatorDeploysSignedPlugin` in [plugins_test.go](../../test/e2e/plugins_test.go) | REQ-e2e-operator-deploys-signed-plugin |
| On kind and k3d, with a grant that approves everything requested, the operator refuses an image nobody signed and one signed by a key made for the test that the owner doesn't trust, whose signature the suite first verifies itself: `SignatureVerified=False/Unsigned` for the first, `False/UntrustedSigner` for the second with the key's fingerprint in the message and `status.untrustedSigners`, `Ready=False/SignatureNotVerified`, no Deployment, pod, allow-list entry or deployed version, and a `Warning` event on the `Plugin` with the condition's reason | `TestOperatorRefusesUntrustedImages` in [refusal_test.go](../../test/e2e/refusal_test.go) | REQ-plugins-unsigned-never-deployed, REQ-plugins-trusted-signers-only, REQ-plugins-operator-verifies-signatures, REQ-plugins-untrusted-signer-named |
| On kind and k3d: a `Plugin` without a `PluginGrant` is verified but gets `Ready=False/NoGrant`, everything it requests pending and nothing deployed, and runs once its grant is applied; the API server refuses an image named by tag alone, and the operator one with a tag next to its digest (`SignatureVerified=False/InvalidImage`, `Ready=False/InvalidSpec`); an upgrade whose manifest asks for a host the grant lacks keeps the old version running (`RunningPreviousVersion`, the host in `pendingApproval`, not on the allow-list) until the grant approves it; the image the catalog pins, copied with its CI signatures from GHCR to the suite's registry, is `Verified` with the catalog's publisher, and the owner-signed one `SignedByTrustedSigner`, `Unverified` | `TestOperatorRequiresGrant`, `TestOperatorRefusesTagReference`, `TestOperatorUpgradeWaitsForGrant`, `TestOperatorVerifiedOnlyWhenCatalogPinned` in [trust_test.go](../../test/e2e/trust_test.go) | REQ-AUTO-12177128A788CEDC, REQ-AUTO-AC7E986366466A6A, REQ-AUTO-8EA5542EFA92FFCD, REQ-plugins-verified-status |
| On kind and k3d, the operator's ServiceAccount may do exactly its Role's verbs in `openfief` and nothing elsewhere, Secrets included, by SubjectAccessReviews; a connector's Secret is mounted into its own pod only, and `openfief plugin uninstall` removes its `Plugin`, grant and Secret | `TestBundleOperatorScope` in [scope_test.go](../../test/e2e/scope_test.go), `TestConnectorCredentialsAndUninstall` in [connector_test.go](../../test/e2e/connector_test.go) | REQ-operator-namespace-scoped-except-service-read, REQ-AUTO-0455DAAE4C01C965, REQ-plugins-uninstall-keeps-data |
| An untrusted signer is named apart from no signature (D-169): keyless by subject and issuer once every other check passes, a key by its hint's fingerprint once its statement covers the digest; a forged hint of a trusted key, another image's statement, an attestation, an expired or foreign certificate name nobody; a trusted signature still decides; the status lists the signers while the refusal stands | `TestInspect` in [verifier_test.go](../../internal/plugins/cosign/verifier_test.go); `TestDecideNamesUntrustedSigners`, `TestUntrustedSignerErrorMessage` in [untrusted_test.go](../../internal/plugins/untrusted_test.go); `TestPolicyVerifier`; `TestReconcile/an_image_signed_by_an_untrusted_signer_names_it_in_the_status` | REQ-plugins-untrusted-signer-named |
| Flags, API types, controller setup | `TestParseFlags` in [main_test.go](../../cmd/operator/main_test.go); `TestAddToScheme`, `TestDeepCopyIsIndependent`; `TestSetupWithManager` | TEST-operator-cmd, TEST-operator-api |

The reconciler tests use envtest: a real `kube-apiserver` and `etcd` with the CRDs from `deploy/crds`, and no other controllers. Run everything with `task test`, which installs envtest 1.37.0 into `.bin/envtest` and sets `KUBEBUILDER_ASSETS`. A plain `go test ./internal/plugins/operator/...` fails those tests fast without it. `task gen:check` fails if the CRDs, `role.yaml` or the deepcopy code differ from what `task gen` generates from the Go markers.

What the tests don't show:

- envtest has no Deployment controller and no garbage collector, so `Ready` never reaches `Running` in a unit test; the end-to-end suite covers both, for one plugin.
- The CRD's image pattern is not exercised by a test; only `ParseImageRef` is.
- Since the CRDs refuse `--` in names and roles (D-89), no two valid Plugins mount one Secret, so `ownSecrets`'s `SecretHeld` can't be reached through the API server; only `TestMayMountSecrets` exercises the decision behind it.
- From reading the code: if the operator is down when a `Plugin` is deleted, nothing removes that plugin's allow-list key afterwards, because no event arrives for an object that no longer exists. A reinstall under the same name overwrites the key.
- From server-side apply's rules, not a test: a re-apply restores the fields the operator owns, but keeps fields another field manager added, such as an extra container, volume or environment variable added with `kubectl edit`. NetworkPolicy rule lists are atomic, so they are restored whole.
- The cosign tests run against an in-process registry and sigstore-go's virtual Sigstore. No test reads a real registry such as GHCR or a bundle from the public-good instance; `TestTrustedRoot` only checks that the bundled root loads.
- From reading the code: the signed-image cache lives in memory. If the operator restarts while a plugin's registry is down, the running version's check is `Unknown`, so the plugin is torn down and comes back on a retry after the registry does.
- The end-to-end suite ([test/e2e](../../test/e2e/main_test.go), `task e2e` on kind or k3d) installs the operator with the demo's manifests and deploys two plugins through it, `nbp-fx` as instance `nbp-e2e` and the demo's `ui` instance of the built-in UI. `task e2e:images` pushes their images to a registry container on the cluster's Docker network ([e2e-images.sh](../../scripts/e2e-images.sh)); the suite signs them there with a key it makes at run time and never writes down, and adds the public key to `openfief-trusted-signers` before the operator starts ([registry_test.go](../../test/e2e/registry_test.go)). The operator reads that registry over plain HTTP because its address is a private IPv4 address, which go-containerregistry allows; GHCR, the keyless CI signature and the public-good trust root are not exercised. The instance's config starts its sync in 2999, so the connector never calls NBP. It also pushes two synthetic images with the connector's manifest label straight to that registry, one unsigned and one signed with a second key made for the test and never trusted, and checks that the operator refuses both, the second as `UntrustedSigner` naming the key ([refusal_test.go](../../test/e2e/refusal_test.go)). The suite's bundle run installs the operator from the release bundle instead and has the CLI built from the checkout install the UI through it ([firstrun_test.go](../../test/e2e/firstrun_test.go)). Not checked end to end: a manifest that differs from the signed label, and the egress proxy actually forwarding a CONNECT. The UI runs with its browser path `/`, and the suite reaches it only through the core (D-81).

## Not built yet

- **D-43**: the catalog lists no plugin, so the `openfief` CLI's preview of the signature check (`cosign.Verifier` and the same trust policy) never shows a verified plugin yet.
- Private registries: the operator and the CLI read registries anonymously.
- Plugin resources are one fixed size: a manifest can't ask for more or less.
- **D-12**, partly: the end-to-end suite deploys three signed plugins through the operator, refuses images unsigned, signed by an untrusted key or named by tag, and holds an upgrade until its grant approves it (see [Verification](#verification)); `openfief plugin upgrade` itself is not in it.
- **D-169**, for key signatures: an untrusted key is named by the fingerprint its signature's hint claims, which nobody can check without the key. A signature whose hint is missing, or isn't a SHA-256, names nothing, and the image is refused as `Unsigned`. Keyless signatures are named only after every check but the identity passes.
