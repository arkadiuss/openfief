---
title: Install a release
weight: 5
description: Install an OpenFief alpha on your own Kubernetes cluster from its release bundle, database included, after verifying the CLI and every image with cosign, and create the first passkey.
covers:
  - scripts/release-verify.sh
  - scripts/tests/release-verify.test.sh
  - scripts/release-fetch.sh
  - scripts/tests/release-fetch.test.sh
---

Every OpenFief release, an alpha included, ships everything an install needs as assets of its GitHub release, its database included, and the first release is an alpha. This guide installs one on a cluster of your own, with synthetic or real data, and checks every file and image it runs against the identity of OpenFief's release pipeline, or against a pinned checksum, before anything reaches the cluster. If Flux or Argo CD should apply it from a repository, read steps 1 to 3 here and go on with [Manage OpenFief with GitOps](gitops.md).

An alpha is a GitHub pre-release, so the releases page lists it, but `latest` never points at it: name its version. The examples use `2026.11.0-alpha.4`; use the version you are installing.

| Asset | What it is |
|---|---|
| `openfief-crds-<version>.yaml` | The `openfief` namespace with its default compute resources (a LimitRange) and the `Plugin` and `PluginGrant` custom resource definitions, the part a cluster admin applies (D-15) |
| `openfief-install-<version>.yaml` | The operator, the egress proxy, the core and [SpiceDB](../concepts/identity.md#authorization), each of ours pinned to the digest the release signed (D-17), and SpiceDB's third-party image to the tag and digest this release was built with |
| `openfief-db-<version>.yaml` | The database: a minimal [CloudNativePG](https://cloudnative-pg.io) cluster `openfief-db`, for you to edit (D-14), with SpiceDB's database and role in it (D-164) |
| `cnpg-1.30.2.yaml` | CloudNativePG's own release manifest, byte for byte, at the version the end-to-end tests run |
| `openfief-<version>-<os>-<arch>` | The `openfief` CLI for `linux` and `darwin` (macOS) on `amd64` and `arm64` |
| `openfief-<version>.cdx.json` | The CLI's software bill of materials, in CycloneDX |
| `openfief-<version>-SHA256SUMS` | The checksums of the CLI files and the SBOM |
| `<file>.sigstore.json` | The keyless cosign signature of each CLI file, the SBOM and the checksums |
| `openfief-docs-<version>.tar.gz` | These docs as of the release, to read offline |

```mermaid
flowchart LR
  dl["1. Download<br/>the assets"] --> vc["2. Verify the CLI<br/>cosign verify-blob"]
  vc --> vi["3. Verify the images<br/>cosign verify"]
  vi --> db["4. CloudNativePG<br/>(skip if it runs)"]
  db --> ap["5. Apply the CRDs,<br/>the database, the install"]
  ap --> ui["6. Install the<br/>built-in UI"]
  ui --> en["7. openfief enroll:<br/>the first passkey"]
```

## Before you start

- **A Kubernetes cluster** whose network plugin enforces NetworkPolicy, since every OpenFief component runs behind one: k3s and kind do out of the box. A default storage class, or one you name in the database's manifest. The end-to-end tests install each release's bundle, CloudNativePG and the database included, on k3s and on kind.
- **kubectl**, with a kubeconfig that is a cluster admin for step 4's operator and step 5's CRDs, and that has `get` and `list` on pods and `create` on `pods/exec` and `pods/portforward` in `openfief` for `openfief enroll` and `openfief check balances`.
- **cosign** 3 or later, the version the release signs with, to verify the signatures ([sigstore/cosign](https://github.com/sigstore/cosign)).
- **The GitHub CLI** (`gh`), or `curl`, to download the assets.
- **Encryption at rest.** OpenFief keeps credentials in Kubernetes Secrets and leaves their encryption to the cluster (D-29): turn on etcd encryption at rest (k3s: `--secrets-encryption`), and keep the database's disks and backups encrypted.

## 1. Download the assets

```bash
VERSION=2026.11.0-alpha.4
OS=linux     # or darwin
ARCH=amd64   # or arm64
gh release download "$VERSION" --repo arkadiuss/openfief \
  --pattern "openfief-crds-$VERSION.yaml" --pattern "openfief-install-$VERSION.yaml" \
  --pattern "openfief-db-$VERSION.yaml" --pattern "cnpg-1.30.2.yaml" \
  --pattern "openfief-$VERSION-$OS-$ARCH" --pattern "openfief-$VERSION-$OS-$ARCH.sigstore.json" \
  --pattern "openfief-$VERSION-SHA256SUMS" --pattern "openfief-$VERSION-SHA256SUMS.sigstore.json"
```

Without `gh`, each asset is at `https://github.com/arkadiuss/openfief/releases/download/$VERSION/<asset>`. If your cluster already runs CloudNativePG, leave out `cnpg-1.30.2.yaml`.

## 2. Verify the CLI

The release workflow, `release.yml`, signs every CLI file keylessly in the run that published the release, and only the repository owner can publish one, only from `main`. So a CLI file is genuine when its signature's certificate names exactly that workflow on `main`, issued to GitHub Actions, in a run of `arkadiuss/openfief` on `refs/heads/main` (D-181). Check the binary and the checksums file, then the checksum:

```bash
for f in "openfief-$VERSION-$OS-$ARCH" "openfief-$VERSION-SHA256SUMS"; do
  cosign verify-blob --bundle "$f.sigstore.json" \
    --certificate-identity https://github.com/arkadiuss/openfief/.github/workflows/release.yml@refs/heads/main \
    --certificate-oidc-issuer https://token.actions.githubusercontent.com \
    --certificate-github-workflow-repository arkadiuss/openfief \
    --certificate-github-workflow-ref refs/heads/main \
    "$f"
done
sha256sum --check --ignore-missing "openfief-$VERSION-SHA256SUMS"   # macOS: shasum -a 256 --check --ignore-missing
```

Each `cosign` call prints `Verified OK`, and the checksum `OK`. Anything else, stop: the file isn't what the release published. Then put the CLI on your `PATH`:

```bash
install -m 0755 "openfief-$VERSION-$OS-$ARCH" ~/.local/bin/openfief
openfief version
```

`openfief version` prints `openfief <version> commit <commit>`: the version you downloaded, and the commit the release tagged. A CLI built from the repository says `dev` instead. `2026.11.0-alpha.1` predates the command, so it prints its usage instead.

## 3. Verify the images

The install file names each image by the digest the release signed, so what you verify is exactly what the cluster will run. The images are signed by a different workflow from the CLI: `images.yml`, which the release workflow calls to build them, and the certificate names the workflow that signed, so this identity is `images.yml` on `main`. Because `images.yml` is a reusable workflow, any other repository could call it and get a certificate with that same identity for its own build; the last two flags pin the repository and ref of the run that signed, which only OpenFief's own run on `main` has. It is the same identity the operator trusts for first-party plugins:

```bash
sed -n 's/^ *image: *//p' "openfief-install-$VERSION.yaml" | sort -u | grep '^ghcr.io/arkadiuss/openfief/' |
  while read -r image; do
    cosign verify "$image" \
      --certificate-identity https://github.com/arkadiuss/openfief/.github/workflows/images.yml@refs/heads/main \
      --certificate-oidc-issuer https://token.actions.githubusercontent.com \
      --certificate-github-workflow-repository arkadiuss/openfief \
      --certificate-github-workflow-ref refs/heads/main >/dev/null &&
      echo "verified $image"
  done
```

It takes every image of OpenFief's the file runs and prints `verified` for three of them, the operator, the egress proxy and the core, each as `ghcr.io/arkadiuss/openfief/<name>@sha256:<digest>`. An image it doesn't print, or one named by a tag rather than a digest, means the file isn't the one the release signed. The file runs one image that isn't OpenFief's, which no OpenFief signature covers, so the command leaves it out: SpiceDB (`quay.io/authzed/spicedb`). It is named by its version and its digest in the file (`sed -n 's/^ *image: *//p' "openfief-install-$VERSION.yaml" | grep -v '^ghcr.io/'`); Authzed publishes no signature for it, so compare the digest with the registry's for that version if you want to check what it is. The Job that generates SpiceDB's credentials runs the core's own image, which the command above verifies with the rest. SpiceDB is the authorization database the core can use to decide which accounts a token or a plugin views ([Identity](../concepts/identity.md#authorization)); the core uses it by default ([Run without SpiceDB](#run-without-spicedb)).

## 4. Install CloudNativePG

OpenFief keeps its record in PostgreSQL run by CloudNativePG (D-14). If your cluster already runs CloudNativePG, skip this step: step 5's database is a plain `postgresql.cnpg.io/v1` Cluster, and the end-to-end tests run it on 1.30.2.

Otherwise install the operator from the release's copy of CloudNativePG's manifest. The release ships it unchanged, and its checksum is pinned in OpenFief's repository (`CNPG_MANIFEST_SHA256` in `Taskfile.yml`), the same sum as the file CloudNativePG publishes for that version, so check it first:

```bash
echo "ea4cc355b394e10661d30c6b409cefb19029dd973bccb76b1ed8c789985bc68c  cnpg-1.30.2.yaml" | sha256sum --check   # macOS: shasum -a 256 --check
kubectl apply --server-side -f cnpg-1.30.2.yaml
kubectl -n cnpg-system rollout status deployment/cnpg-controller-manager --timeout=5m
```

The checksum prints `OK`; anything else, stop. The manifest is the same file as `https://github.com/cloudnative-pg/cloudnative-pg/releases/download/v1.30.2/cnpg-1.30.2.yaml`, so you can apply that instead, after the same check.

## 5. Apply the CRDs, the database and the install

`openfief-db-$VERSION.yaml` is the smallest database that works: a CloudNativePG cluster `openfief-db` with one instance on the cluster's default storage class and 10 GiB, requesting 100m CPU and 256 MiB of memory and limited to 1 GiB of memory (D-182). Edit it before you apply it: you size it, so set the storage and the resources for your machine and your history, set a `storageClass`, add CloudNativePG's backups. The memory limit is the most PostgreSQL may use before Kubernetes restarts it; there is no CPU limit, since CPU is only throttled. Keep its two log settings, also in a Cluster of your own: by default PostgreSQL logs the row a statement failed on, which can be a holding of yours (D-309). A database error is then in the core's log instead, by its SQLSTATE. It pins PostgreSQL 18, by its major version; approvals need 17 or newer, also in a Cluster of your own. If your database already runs, check its version before you apply a file with the pin ([Upgrade](#upgrade), step 5): one below 18 would be upgraded in place. One on 18 only restarts, when its image differs. Keep its name, its namespace, `openfief`, and its database and owner, both `openfief`: the install reads its connection string from the Secret `openfief-db-app` that CloudNativePG creates for that cluster. Keep the second object too, the `Database` `spicedb`, and the `managed` role `spicedb` in the Cluster: they are SpiceDB's own database and role in it (D-164), so SpiceDB's tables and password stay apart from OpenFief's. If you run a Cluster of your own instead, add that role, `name: spicedb`, `ensure: present`, `login: true` and `passwordSecret: {name: openfief-db-spicedb}`, and the `Database` object, to it. The install's Job generates the Secret `openfief-db-spicedb` with the role's password, and `openfief-spicedb-key` with the key SpiceDB and the core share, once, from random bytes in the cluster; nothing of them is in the files, and CloudNativePG reports the role as not yet reconciled until the Job has made the Secret, which it keeps trying. SpiceDB answers every authorization check of the core (`--authz=spicedb`, the default, D-164). The core does not wait for the Job to start: until the file the Secret is mounted from holds the key and SpiceDB has answered once, it refuses every authorization check and reports not ready (see [Identity](../concepts/identity.md)), then goes on by itself. While it isn't ready, `kubectl -n openfief logs deploy/openfief-core` and its `/readyz` say what it waits for, by name: the Secret `openfief-spicedb-key`, or the role or the database `spicedb` that the Cluster doesn't have yet.

Then apply, in this order: the CRDs file creates the namespace the database and the install go into, and the core waits for its database.

```bash
kubectl apply --server-side -f "openfief-crds-$VERSION.yaml"
kubectl apply --server-side -f "openfief-db-$VERSION.yaml"
kubectl -n openfief wait cluster.postgresql.cnpg.io/openfief-db --for=condition=Ready --timeout=10m
kubectl apply --server-side -f "openfief-install-$VERSION.yaml"
for d in openfief-operator egress-proxy openfief-core openfief-spicedb; do
  kubectl -n openfief rollout status "deployment/$d" --timeout=5m
done
```

The install file holds a Job that generates SpiceDB's two credentials the first time. A Job's pod template can't change once it exists and every release has a new core image, so the Job is named for the release, `openfief-init-credentials-<version>`, and carries the label `app.kubernetes.io/name=openfief-init-credentials`: an upgrade applies a new Job, which keeps the Secrets that exist and rotates nothing. With plain `kubectl`, the completed Jobs of earlier releases stay, one per upgrade, and do no harm. To clear them, delete them before you apply the next release, or prune them after it:

```bash
kubectl -n openfief delete job -l app.kubernetes.io/name=openfief-init-credentials
kubectl apply --server-side --prune --prune-allowlist=batch/v1/Job -l app.kubernetes.io/name=openfief-init-credentials -f "openfief-install-$VERSION.yaml"
```

The first command is plain: it deletes the Jobs before the apply, and the apply makes this release's again, which only keeps the Secrets. The second applies the objects that carry the label (the Job and its ServiceAccount, Role, RoleBinding and policy) and deletes the Jobs with the label that this file no longer holds; run it after the ordinary apply, not instead of it.

Nothing is exposed outside the cluster: every Service is a ClusterIP (D-28). [Expose OpenFief](expose.md) adds a route when you want one.

### Run without SpiceDB

SpiceDB answers authorization by default, and the install file runs it next to the core. To opt out, have the core answer from its own grants table instead, with the same rules: the owner acts on every account, and a viewer, a script token and a view plugin view exactly the accounts their grants cover (D-163, D-209). Replace `--authz=spicedb` in the args of the core's Deployment with `--authz=policy`, with a kustomize patch or `kubectl -n openfief edit deployment/openfief-core`, and pass `--authz=policy` to the core's own token commands as well, which answer from SpiceDB otherwise: `kubectl -n openfief exec deploy/openfief-core -- /core token issue --authz=policy --name my-script`. The core then reads nothing of SpiceDB, which keeps running, unasked; to switch back, put `--authz=spicedb` back, and the core's start reconciles SpiceDB with every grant made meanwhile. Each upgrade's install file brings `--authz=spicedb` again, so repeat the patch after it.

## 6. Install the built-in UI

The UI is a plugin like any other ([Built-in UI](../concepts/ui.md)), and the passkey pages are its pages, so install it before the first passkey. The CLI embeds the release's catalog, which pins each first-party plugin to the digest the release signed (D-88). The catalog keeps every release's entries, and the CLI refuses a name that several versions share rather than pick one (D-90), so name the version you are installing:

```bash
openfief plugin install ui --version "$VERSION"
```

It shows what the UI's signed manifest requests and asks you to confirm. With `--export` it writes the `Plugin` and `PluginGrant` as YAML instead of applying them, for [GitOps](gitops.md); releases up to `2026.11.0-alpha.4` call that flag `--print`, which keeps working.

The operator then verifies the image again and starts the UI. The passkey pages are the UI's, so wait until it is ready before you enrol:

```bash
kubectl -n openfief wait plugin.openfief.io/ui --for=condition=Ready --timeout=5m
```

## 7. Create the first passkey

```bash
openfief enroll
```

It forwards `localhost:8080` to the core, prints a one-time link such as `http://localhost:8080/enroll#code=ofenroll_...`, valid for 15 minutes, and keeps forwarding until Ctrl-C (D-60, D-80). Open the link on the same machine and create the passkey; that signs you in, and the first-run wizard takes you on to your first account. A passkey works only on the hostname it was made on, so with a route of your own, make the first one there instead: `openfief enroll --origin https://fief.example.org`, for an origin the core allows ([Expose OpenFief](expose.md)).

## Check your accounts

Once your connectors have imported your accounts, check that OpenFief agrees with your institutions:

```bash
openfief check balances
```

It lists every balance your institutions reported, each position and each cash balance of each account: what the institution reported, what OpenFief derived from your transactions, the difference, and `pass` or `FAIL`. Cash passes within 0.01 of its currency; a position passes only when the units are equal. By default you see the latest report of each position and cash balance; `--all` lists every one, and `--json` prints the same as JSON for a script. Open XTB CFD positions aren't booked (D-24), so they appear under *flagged, unsupported*, counted per connector instance, and aren't checked.

The command exits with status 1 when any balance fails, so a script can act on it. It runs the check in the core's pod with your kubeconfig, as `openfief enroll` does, so only you get the report, and the values appear only in your terminal: the core logs only that the check ran, with counts. A failed balance usually means a transaction OpenFief couldn't book yet, a row an import left out, which the attention items list, or cash to enter as a checkpoint ([Read API](../concepts/read-api.md#the-owners-balance-check)).

## Upgrade

An upgrade puts a newer release over the one you run, with the same files, the same commands and the same order as the install. Your data stays in the database: from the first release on, every change to what is stored ships with a migration of what is already stored (D-161), which the core applies when it starts, each context under its own lock, so a core that starts twice applies each migration once. A migration only moves forward, so the way back is your backup. Keep the core stopped until a restore has ended, and then look through the grants, tokens and viewers it brought back: those you revoked since the backup are in force again. View plugins that were installed anew, as in a new cluster, start with no access: grant them their accounts again on the Access page ([Identity](../concepts/identity.md#authorization), "Grants after a restore").

1. **Read the release notes** for the version you are moving to. Until the first beta the read API and the plugin contracts may break between releases, and a breaking change is listed there.
2. **Back up the database.** CloudNativePG's backups, or a dump you keep outside the cluster, for example `kubectl -n openfief exec openfief-db-1 -c postgres -- pg_dump -Fc openfief >openfief.dump`.
3. **Download and verify the new release**, steps 1 to 3 above with its version: the CLI and its checksums with `cosign verify-blob`, then every image the install file runs with `cosign verify`. Put its `openfief` CLI on your `PATH`, over the old one. If the release ships another CloudNativePG manifest than the one you run (its file name says the version), check its checksum as in step 4 and apply it first, then wait until it has restarted the database:

   ```bash
   CNPG=1.30.2   # the version in the manifest's file name
   until [ "$(kubectl -n openfief get pod openfief-db-1 -o jsonpath='{.spec.initContainers[0].image}' 2>/dev/null)" = "ghcr.io/cloudnative-pg/cloudnative-pg:$CNPG" ]; do sleep 5; done
   kubectl -n openfief wait pod/openfief-db-1 --for=condition=Ready --timeout=5m
   ```

   A new CloudNativePG restarts the database soon after it starts, and the restart can take 3 minutes, since PostgreSQL first waits for the core to close its connections. OpenFief is unavailable meanwhile. Don't go on before it ends: SpiceDB can't start without the database and tries again ever more slowly, so step 6 could time out.
4. **Apply the CRDs**, with the new release's file:

   ```bash
   kubectl apply --server-side -f "openfief-crds-$VERSION.yaml"
   ```

5. **Bring your database file up to date.** First see which PostgreSQL your database runs:

   ```bash
   kubectl -n openfief exec openfief-db-1 -c postgres -- psql -Atc 'SHOW server_version'
   kubectl -n openfief get cluster.postgresql.cnpg.io/openfief-db -o jsonpath='{.spec.imageName}{"\n"}'
   ```

   **Keep your own major version.** From the first release after `2026.11.0-alpha.3` on, our file pins PostgreSQL 18 in `spec.imageName`. If the first number above isn't 18, don't copy that line: leave `spec.imageName` in your copy at the image the second command printed. A newer major version there makes CloudNativePG upgrade the database as soon as you apply the file, without asking and with the database stopped, and an older one is refused. OpenFief itself doesn't need 18; approvals need 17 or newer. Upgrade the major version on its own, another day, after a backup. From the first release after `2026.11.0-alpha.4` on, that line also pins the image by its digest. Copying it restarts the database once: after you apply your file, wait until the database runs the new image, before you go on to step 6:

   ```bash
   until [ "$(kubectl -n openfief get pod openfief-db-1 -o jsonpath='{.spec.containers[0].image}' 2>/dev/null)" = "$(kubectl -n openfief get cluster.postgresql.cnpg.io/openfief-db -o jsonpath='{.spec.imageName}')" ]; do sleep 5; done
   ```

   `openfief-db-$VERSION.yaml` is the one file you edited, so don't apply the new one over it: compare it with the file you applied, `diff openfief-db-<old version>.yaml openfief-db-$VERSION.yaml`, copy what changed into your edited copy and apply that. The first release after `2026.11.0-alpha.3` also adds `log_min_messages` and `log_min_error_statement` under `spec.postgresql.parameters`: copy both, they keep your holdings out of the database's log. It also adds `smartShutdownTimeout: 10` under `spec`, so that restarting the database doesn't wait minutes for open connections. A release can add objects to it: the first release after `2026.11.0-alpha.1` adds SpiceDB's `Database` and its `managed` role (step 5 above). They are required: SpiceDB answers authorization by default, and without its role and database it can't start, so the new core refuses every authorization check and doesn't become ready, and its `/readyz` and log say that the `openfief-db` cluster has no role or no database `spicedb` yet. [Run without SpiceDB](#run-without-spicedb) if you'd rather not run it. Then wait for the cluster:

   ```bash
   kubectl apply --server-side -f openfief-db.yaml   # your copy, with the new release's changes in it
   kubectl -n openfief wait cluster.postgresql.cnpg.io/openfief-db --for=condition=Ready --timeout=10m
   ```

6. **Apply the install** and wait for every rollout, as in step 5. The core of the new release migrates the database before it serves, so its rollout takes a little longer than usual:

   ```bash
   kubectl apply --server-side -f "openfief-install-$VERSION.yaml"
   for d in openfief-operator egress-proxy openfief-core openfief-spicedb; do
     kubectl -n openfief rollout status "deployment/$d" --timeout=5m
   done
   ```

   A release that adds a Deployment to the install, such as SpiceDB, rolls it out too; add its name to the loop. The credentials Job of this release makes SpiceDB's two Secrets only if they are missing and rotates nothing, so credentials you made yourself stay (D-216); the commands under step 5 clear the Jobs of earlier releases.

7. **Upgrade the plugins you installed**, only after step 6 has finished: from the first release after `2026.11.0-alpha.4` on, the CLI writes a `Plugin` without its config schema, which an earlier operator refuses as `ManifestMismatch`. The plugins you run keep running through the upgrade of OpenFief, and nothing about them needs to change.

   An upgrade never changes a plugin's image by itself (D-47): `openfief plugin list` lists your instances, and `openfief plugin upgrade ui <version>` verifies the release's new image, shows how its permissions differ from the installed one and applies it only when you confirm. Do it for each instance, the built-in UI first:

   ```bash
   openfief plugin upgrade ui "$VERSION"
   kubectl -n openfief wait plugin.openfief.io/ui --for=condition=Ready --timeout=5m
   ```

   An upgrade keeps the instance's config. If it stops with `config rejected` and names keys that are `not allowed`, the new version no longer has those settings, and nothing was changed: save the config without them to a file and run the same command with `--config <file>`. For the built-in UI's Ask box limits, [Models](../concepts/models.md) (Upgrading across A1) says where they went.

   **The treasury bond connector is renamed** from the first release after `2026.11.0-alpha.3` on: the plugin `treasury-bonds` is `pl-treasury-bonds`, and so is its [institution](../glossary.md). Upgrade the instance you have; don't install the new plugin beside it. The stored accounts are migrated when the core starts, and the plugin you run keeps working until you upgrade it. Upgrade OpenFief and the `openfief` CLI first, then your instance, by its own name, which stays (`openfief plugin list` shows it):

   ```bash
   openfief plugin upgrade treasury-bonds "$VERSION"
   ```

   The upgrade shows the new image and that the institution `treasury-bonds` is replaced by `pl-treasury-bonds`, and applies it when you confirm. Your accounts, their lots and what was booked stay, and nothing is booked again. A new install names the new plugin: `openfief plugin install pl-treasury-bonds --version "$VERSION"`; the versions before stay under the old name.

   **The EODHD connector asks for one more permission** from the first release after `2026.11.0-alpha.3` on: to be told the instruments your fiefs may trade (D-123). Upgrade OpenFief and the `openfief` CLI first, since older ones refuse the connector's new image as one without a valid manifest label. The connector's upgrade then shows the permission and approves it when you confirm. Applied another way, it waits until you add `fiefInstruments: true` to its PluginGrant. If you decline it, the version you have keeps running, and the connector can't be upgraded without that permission.

8. **Check.** `kubectl -n openfief get pods` lists everything running and `openfief check balances` agrees with your institutions as before. Two things happen on their own, and neither needs you:
   - The **first start of the first core that has grants**, the first release after `2026.11.0-alpha.1`, gives the household grant to every script token that may still be used and to every installed view plugin, once, each with its audit entry, and writes it to SpiceDB, so none loses access (D-209). A token you create afterwards has no grant until you give it one on the Access page. A restart, or the next upgrade, changes no grant.
   - **New passkeys and links need your signature** from the first release after `2026.11.0-alpha.3` on (D-183). Adding a passkey and making an enrollment link, a viewer's invitation included, ask for a tap of a passkey you already have. Until you upgrade the built-in UI (step 7), its older pages are refused for both, and say to update it. A link made before the upgrade still works until it expires, 24 hours at most, and was made without a signature: after upgrading, look through your passkeys in Settings and the pending invitations on the Access page, and remove or cancel what you don't recognize.
   - **Agents and models stay off.** The one switch in Settings is off unless you turned it on, and an upgrade doesn't turn it on (D-212).

OpenFief's end-to-end tests run this upgrade, on k3s and on kind, from the published `2026.11.0-alpha.1`: they install it as steps 1 to 7 do, seed it with the synthetic demo dataset, upgrade it to the release candidate with the commands above, and check that every stored record is unchanged, that the cutover ran once, that SpiceDB's Secrets exist, that the upgraded core answers from SpiceDB with the cutover's grants in it, that the agentic switch is off, and that the core is ready and the UI serves ([Delivery pipeline](../dev/pipeline.md#ci-on-pull-requests-and-main)).

## What next

- [Expose OpenFief](expose.md): reach the install from your browser and scripts without a port-forward.
- Install a connector for each thing you hold, with `openfief plugin install <name> --version "$VERSION"` ([Plugins](../concepts/plugins.md)):

  | For | `<name>` |
  |---|---|
  | An XTB account | `xtb` ([Import an XTB account](xtb.md)) |
  | An Interactive Brokers account | `ibkr-flex` |
  | Polish treasury bonds | `pl-treasury-bonds` (`treasury-bonds` up to `2026.11.0-alpha.3`) |
  | Exchange rates from the Polish central bank | `nbp-fx` |
  | Prices of shares and funds | `eodhd` |

- [Manage OpenFief with GitOps](gitops.md): keep the install and its plugins in a repository that Flux or Argo CD applies.
- [Script the read API](read-api.md).

OpenFief's release pipeline runs these same steps, 1 to 7, against every release it publishes, on a fresh kind cluster with the release's own assets ([Delivery pipeline](../dev/pipeline.md#releases)).

From the first release on, every change to stored data ships with a migration of what is already stored (D-161), so a later release keeps the record this one starts: [Upgrade](#upgrade) says how to move to it. Verify each release's assets the same way before you apply them.
