---
title: Manage OpenFief with GitOps
weight: 7
description: Keep an OpenFief install and its plugins in a Git repository that Flux or Argo CD applies, with every plugin's permissions approved in a reviewed commit.
covers:
  - internal/plugins/cli/**
  - internal/plugins/kube/instances.go
---

OpenFief can be run entirely from Git. A release is a few YAML files, and the `openfief` CLI writes a plugin as YAML instead of applying it when you pass `--export` (D-46). `--export` is there from the first release after `2026.11.0-alpha.4` on; an earlier CLI takes only `--print`, its older name, which keeps working. A controller such as [Flux](https://fluxcd.io) or [Argo CD](https://argo-cd.readthedocs.io) applies what you commit. Git doesn't replace the signature check: the operator verifies every plugin image itself, however the `Plugin` reached the cluster (D-56). It doesn't check the release's own files, so verify those before you commit them.

**Committing a plugin's `PluginGrant` approves its permissions.** An interactive install shows them and waits for your `y`. With GitOps that question becomes the review of the commit, so read the grant before you merge it.

If you already installed plugins with the CLI, read [Move plugins you installed with the CLI](#move-plugins-you-installed-with-the-cli) first.

## Lay out the repository

```
openfief/
  crds/openfief-crds.yaml          the release's file, unchanged
  database/openfief-db.yaml        your edited copy
  install/
    kustomization.yaml             the file below, and your patches
    openfief-install.yaml          the release's file, unchanged
  plugins/
    kustomization.yaml
    render.sh                      writes the plugin files below
    config/ollama.json             a plugin's config, input of render.sh
    ui.yaml
    ollama.yaml
```

Keep `openfief/` outside the directory your controller already applies, such as the `--path` of `flux bootstrap`. That one prunes, and it would own the CRDs and the database too, whatever you set below. Put only the Flux Kustomizations or the Argo CD Applications there.

Download and verify the release's files as in steps 1 to 3 of [Install a release](install.md), then commit them under these names. CloudNativePG comes first, from its Helm chart or the release's manifest, then `crds`, `database`, `install` and `plugins`.

**Never let the controller delete `crds` or `database`.** The CRDs file holds the `openfief` namespace, so deleting it deletes everything in there, and deleting the database's Cluster deletes your record.

### With Flux

Make one Kustomization for each directory. The database's is the one to get right:

```yaml
apiVersion: kustomize.toolkit.fluxcd.io/v1
kind: Kustomization
metadata:
  name: openfief-database
  namespace: flux-system
spec:
  dependsOn:
    - name: openfief-crds
  interval: 10m
  path: ./openfief/database
  prune: false
  healthChecks:
    - apiVersion: postgresql.cnpg.io/v1
      kind: Cluster
      name: openfief-db
      namespace: openfief
  sourceRef:
    kind: GitRepository
    name: flux-system
```

| Kustomization | `dependsOn` | `prune` | Health |
|---|---|---|---|
| `openfief-crds` | CloudNativePG's | `false` | `wait: true` |
| `openfief-database` | `openfief-crds` | `false` | `healthChecks` on the Cluster alone, as above |
| `openfief-install` | `openfief-database` | `true` | `wait: true` |
| `openfief-plugins` | `openfief-install` | `true` | not needed |

`dependsOn` waits until a Kustomization is healthy only if that one checks its health, hence the last column. Don't set `wait: true` on the database: its second object, the `Database` for SpiceDB, needs a password that a Job in `install` creates, so the two would wait for each other. Pruning `install` clears the credentials Job of the release before, which is named for its version.

### With Argo CD

- Add the annotation `argocd.argoproj.io/sync-options: Prune=false,Delete=false` to everything in `crds` and `database`, with `commonAnnotations` in a `kustomization.yaml` there. `Prune=false` alone doesn't cover deleting the Application.
- Turn on pruning (`automated.prune: true`) for `install` and `plugins`. Without it, a plugin you delete from Git keeps running with its permissions.
- Set the sync option `ServerSideApply=true`, as the install guide's commands use server-side apply.
- Don't make `install` wait until everything in `database` is healthy, for the reason above.

### Change the install

Put your changes in a kustomize patch, so the release's file stays as you verified it. This one adds the origin of your own route ([Expose OpenFief](expose.md)):

```yaml
# install/kustomization.yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
  - openfief-install.yaml
patches:
  - patch: |-
      apiVersion: apps/v1
      kind: Deployment
      metadata:
        name: openfief-core
        namespace: openfief
      spec:
        template:
          spec:
            containers:
              - name: core
                env:
                  - name: OPENFIEF_AUTH_ORIGINS
                    value: http://localhost:8080,https://fief.example.org
```

A container's `args`, such as `--authz`, can't be patched one by one this way: the patch would replace all of them.

## Add a plugin

`openfief plugin install <name> --version <version> --export` verifies the image and checks your config like any install, then writes the `Plugin` and `PluginGrant` to standard output and the summary of permissions to standard error. It never contacts the cluster. The CLI's catalog is the one of its own release, so use the CLI of the version you install.

Keep the command in a script, since you need the same flags again at every upgrade. With a CLI that has no `--export`, such as the one of the version below, write `--print` in its place:

```bash
#!/usr/bin/env bash
# plugins/render.sh: writes every plugin's manifests. Run it, then read `git diff`.
set -euo pipefail
cd "$(dirname "$0")"
VERSION=2026.11.0-alpha.4

render() { # <instance> <catalog name> [flags of plugin install]
  local yaml
  yaml="$(openfief plugin install "$2" --version "$VERSION" --name "$1" "${@:3}" --export)"
  printf '%s\n' "$yaml" >"$1.yaml"
}

render ui ui
render ollama model-openai --config config/ollama.json --cluster-service ai/ollama:443
```

A model provider's config, for an Ollama that serves HTTPS in the cluster with a certificate for that host, looks like this:

```json
{
  "baseUrl": "https://ollama.ai.svc.cluster.local/v1",
  "location": "owner_hardware",
  "retention": {"days": 0, "mayTrain": false},
  "models": [{"id": "qwen3:32b", "toolCalling": true, "reasoning": "off"}]
}
```

`"reasoning": "off"` turns off the hidden thinking that would otherwise use up what the model may write for one question; the plugin takes it for Ollama from the first release after `2026.11.0-alpha.3` on, so leave it out with an earlier one ([A model that thinks](../concepts/models.md#a-model-that-thinks)).

List the files in `kustomization.yaml`; the config is only the script's input, so it isn't listed:

```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
  - ui.yaml
  - ollama.yaml
```

Because `plugin install --export` doesn't ask anything or read the cluster, pass what an interactive install would have found out:

| Your plugin | Flag |
|---|---|
| Calls a service in your cluster, such as Ollama | `--cluster-service <namespace>/<service>:<port>`; without it the plugin gets none, and only the summary's line `In-cluster: none picked` says so |
| Is signed by a key or workflow you added yourself | `--trusted-signers <file>`, the same file as in the operator's ConfigMap `openfief-trusted-signers`, which belongs in Git too; the operator reads it only when it starts |
| Must trust a CA of your own | `--extra-ca`, and the [CA bundle](#trust-a-ca-of-your-own) |

It can't compare with what is installed either. Before you merge a connector, check that no other instance has the same `institutions` in its grant, which an interactive install warns about.

For an in-cluster service, the output also holds a Role and a RoleBinding in that service's namespace, so your controller needs the right to create them there. If that namespace has NetworkPolicies, the summary says what to admit.

### What to review

The `PluginGrant` at the end of each file is what you approve: `capabilities`, `egress` hosts, `secrets`, `dataTiers`, in-cluster services and the rest. The `Plugin` above it repeats what the image's signed label declares, in `spec.manifest`. Don't edit that part: the operator compares it with the label and refuses a difference as `ManifestMismatch`.

The config schema is not repeated there, from the first release after `2026.11.0-alpha.4` on: the operator reads it from the signed label and checks your config against it. A `Plugin` rendered before still holds `spec.manifest.configSchema` and keeps working, as long as it is the image's own. **Upgrade the operator before the CLI writes your plugins again:** an operator of an earlier release refuses a `Plugin` without the schema as `ManifestMismatch`, so a new plugin doesn't start and an upgraded one stays on the old version. An earlier CLI works with a newer operator.

Protect the branch so that a grant can't be merged without you. This matters most when an agent or a bot opens the change: printing the YAML is harmless, merging it is the approval.

### Create its Secrets

The CLI never writes credentials. The summary names each Secret the plugin uses, `<instance>--<role>` in the namespace `openfief`, and the label to put on it. Never commit one in plain text: use what you already use for secrets in Git, such as SOPS, Sealed Secrets or the External Secrets Operator. The plugin's pod starts once every Secret that isn't optional exists.

### Give a view its accounts

A `PluginGrant` says what a plugin may reach, not whose accounts it may read. A view such as [Ghostfolio](../concepts/ghostfolio.md) reads nothing until you grant it accounts on the Access page (D-209). Those grants live in OpenFief's database, as passkeys and script tokens do, so Git doesn't bring them back: your database backup does.

## Trust a CA of your own

`openfief plugin ca-bundle set ollama my-ca.pem --export` writes two documents: the Secret `ollama--ca-bundle`, which holds only public certificates, and a `Plugin` with nothing but `spec.caBundleSha256`. The second is a patch for the `Plugin` you already have, and kustomize refuses it as a duplicate if you list it as a resource. Save the two as separate files, and add `--extra-ca` to the plugin's line in `render.sh`:

```yaml
resources:
  - ui.yaml
  - ollama.yaml
  - ollama-ca-bundle.yaml      # the Secret
patches:
  - path: ollama-ca-checksum.yaml   # the Plugin with spec.caBundleSha256
```

As a patch, the checksum also survives the next run of `render.sh`. To rotate the CA, replace both files in one commit: the operator never reads the Secret and restarts the plugin only when the checksum changes.

## Upgrade

Read the release notes, back up the database and verify the new files as in the install guide's [Upgrade](install.md#upgrade), which also says how to bring your database file up to date. Then:

1. Commit the new `openfief-crds.yaml`, your updated `openfief-db.yaml` and the new `openfief-install.yaml`, and wait until they are applied and ready.
2. Install the new release's `openfief` CLI, set `VERSION` in `render.sh`, run it and read `git diff`. A changed digest alone means the plugin asks for nothing new. A change in a `PluginGrant` is a permission you're about to approve or take back.
3. Commit the plugins.

**The treasury bond connector is renamed** from the first release after `2026.11.0-alpha.3` on ([Upgrade](install.md#upgrade)). Change the catalog name in its line of `render.sh` and keep the instance name, for an instance called `treasury-bonds`: `render treasury-bonds pl-treasury-bonds`. The diff then shows the new image, and the institution `pl-treasury-bonds` in place of `treasury-bonds` in both resources.

Don't edit only the image's digest: a version whose manifest differs is refused as `ManifestMismatch`, and the version that ran keeps running. If you commit the new `Plugin` without its new grant, the old version keeps running as well, and the `Plugin`'s `status.pendingApproval` names what is missing.

`render.sh` writes what an install would, so it can't say what changes. `openfief plugin upgrade <instance> <version> --export` can: it reads the installed plugin from your cluster, verifies the new image, writes the new `Plugin` and `PluginGrant` to standard output and applies nothing. On standard error it says how the permissions change, and how the plugin's settings do (added, removed, a new type or default, newly required), from the two images' signed manifests. It keeps the instance's config unless you give `--config`, and fails by name when the new version requires a setting the config lacks. It also says what the new grant approves that the one in the cluster doesn't, such as a permission you took away. It won't write a config that holds a value the plugin's schema marks as secret: a credential belongs in a Secret.

```bash
openfief plugin upgrade ollama 2026.11.1 --export >ollama.yaml.new && mv ollama.yaml.new ollama.yaml
```

Plugin upgrades are always manual (D-47), so don't let Renovate or a similar bot merge them by itself. `openfief plugin upgrade` without `--export` changes the cluster directly. Don't use it on a plugin that Git manages, nor `ca-bundle set` without `--export`: what the CLI writes can stay there after Git drops it, as the next section explains. An upgrade of such a plugin warns and asks a second time.

## Move plugins you installed with the CLI

Render the plugin with the same name, version, config and flags, and commit it. Your controller then takes it over without a restart, as long as the two are the same.

Then hand it over, once per plugin, from the first release after `2026.11.0-alpha.4` on:

```bash
openfief plugin handover ollama
```

Do this because with server-side apply Kubernetes remembers who wrote each entry, and an entry the CLI wrote stays even when your file no longer has it: a permission you meant to take away, or an old manifest entry that makes the operator refuse an upgrade as `ManifestMismatch`. `handover` gives up what the CLI wrote. It first lists what only the CLI holds, which is what goes: permissions, then entries of the `Plugin`, config settings by name only. It asks before doing it (`--yes` answers). From then on, what you delete in Git goes with the controller's next apply.

- It refuses until Git has applied **both** the `Plugin` and the `PluginGrant` with server-side apply. Flux does; for Argo CD set the sync option `ServerSideApply=true`. Anything the openfief CLI, the operator or `kubectl` wrote doesn't count as Git.
- It refuses when only the CLI holds a field the resources need, such as `spec.image`: add it to your file first.
- It only removes. It never adds a permission, and it writes no value. The grant goes first, so a handover that stops half-way leaves less permitted, not more: run it again.
- What `kubectl edit` or another tool wrote stays, and `handover` lists it under "Stays".
- A removed in-cluster service also loses the Role and RoleBinding the CLI made for it.
- A plugin whose Git files already hold everything keeps running: nothing restarts.

A plugin that Git created from the start needs no handover.

Afterwards, `openfief plugin upgrade` without `--export` warns that Git applies the plugin and asks a second time, which `--yes` doesn't answer. `plugin install` never writes over an installed plugin.

## Remove a plugin

Delete its file and its line in `kustomization.yaml`, and its line in `render.sh`. With pruning on, the controller deletes the `Plugin` and the `PluginGrant`, and Kubernetes then removes everything the operator made for them. Remove its Secrets too, wherever you keep them. The data the plugin brought in stays (D-58), but a view's account grants end with it, and adding the view back doesn't restore them.

## Check

```bash
kubectl -n openfief get plugins
openfief plugin list
```

`READY` alone isn't enough after an upgrade: it stays true while the old version keeps running. `UP TO DATE` says whether the version your `Plugin` asks for is the one that runs. It is the `Plugin`'s `UpToDate` condition, from the first release after `2026.11.0-alpha.4` on:

| `UpToDate` | Meaning |
|---|---|
| `True` | What the `Plugin` asks for runs. |
| `False`, `RollingOut` | Its pod isn't available yet. |
| `False`, `ProgressDeadlineExceeded` | The pod didn't become available in time. It may be unable to pull the image: `kubectl -n openfief describe pod`. |
| `False`, `AwaitingApproval` | It asks for more than its `PluginGrant` approves; `status.pendingApproval` names it. |
| `False`, another reason | It was refused, such as `ManifestMismatch`, `Unsigned`, `InvalidConfig` or `NoGrant`; `RegistryUnavailable` means the operator couldn't read the image. |
| `Unknown` | The operator hasn't answered about this version of the `Plugin` yet. |

`kubectl -n openfief describe plugin.openfief.io/<instance>` gives each reason's message. In `openfief plugin list`, `SIGNATURE` must also be `Verified` (`SignedByTrustedSigner` for a plugin that isn't in the catalog).

### Have Flux wait for it

Flux reads a custom resource as ready by its `Ready` condition, which stays true for the old version. Tell it to wait for `UpToDate` instead, in the `Kustomization` of your plugins:

```yaml
spec:
  wait: true
  healthCheckExprs:
    - apiVersion: openfief.io/v1alpha1
      kind: Plugin
      current: >-
        has(status.observedGeneration) && status.observedGeneration == metadata.generation &&
        has(status.conditions) && status.conditions.exists(c, c.type == 'UpToDate' && c.status == 'True')
```

A `Plugin` that isn't current by the `Kustomization`'s `timeout` fails it.

### Have Argo CD wait for it

Argo CD takes the health check of a custom resource from its `argocd-cm` ConfigMap:

```yaml
data:
  resource.customizations.health.openfief.io_Plugin: |
    hs = {status = "Progressing", message = "Waiting for the operator"}
    if obj.status ~= nil and obj.status.observedGeneration == obj.metadata.generation then
      for _, c in ipairs(obj.status.conditions or {}) do
        if c.type == "UpToDate" then
          hs.message = c.reason .. ": " .. (c.message or "")
          if c.status == "True" then
            hs.status = "Healthy"
          elseif c.reason ~= "RollingOut" then
            hs.status = "Degraded"
          end
        end
      end
    end
    return hs
```

Both snippets follow the health check syntax of [Flux](https://fluxcd.io/flux/components/kustomize/kustomizations/#health-check-expressions) and [Argo CD](https://argo-cd.readthedocs.io/en/stable/operator-manual/health/); OpenFief's tests don't run either.

On a new install, create the first passkey once `ui` is ready, with [`openfief enroll`](install.md#7-create-the-first-passkey).

OpenFief's own [demo](../dev/demo.md) is applied by Flux too, plugins and grants included. It takes OpenFief from a signed artifact that CI builds instead of files in Git, and it prunes everything, since its data is synthetic.
