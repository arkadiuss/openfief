# Development lifecycle

Rules without a marker are the author's; **(P)** marks a Claude Code proposal awaiting the author's approval. Commands live in `Taskfile.yml` (`task --list`), not here.

## Flow

1. **Intent.** A behavior change starts from a kibi requirement ([kibi.md](kibi.md)); a product or architecture choice starts from a decision in DESIGN.md.
2. **Branch** from `main`; branches are short-lived and `main` is never committed to directly. The release workflow doesn't commit to `main` either: it opens a pull request with the catalog update of D-88, which the author reviews and merges.
3. **Change** the code with tests at the right level ([testing.md](testing.md)) and the code linked to its requirements.
4. **Local pipeline.** Tests, lint and vulnerability checks run on the pre-commit hook for what the commit can affect, and they are the same checks CI runs in full, so local green means CI green. The hook takes a few minutes at most; its steps are timed.
5. **PR** to `main`; CI repeats the checks and runs the end-to-end tests. Merge when green and reviewed.
6. **`main`** deploys to the demo environment.
7. **Release** through a separate release workflow.

## Tooling

- The Taskfile is the single entry point for all tooling, kibi included. Hooks and CI only call task targets, never tools directly.
- Tool versions are pinned in the Taskfile **(P)**; lefthook manages the git hooks **(P)**. Only one tool owns `.git/hooks`.
- `task vuln` fails on any finding, and also when a vulnerability database can't be reached.
- kibi's relationship shards and `symbols.yaml` merge record by record through kibi's merge driver (`.gitattributes`); `task setup` registers it in each clone.
- The docs site is built in every `task check`, and each push to `main` publishes it ([docs.md](docs.md)).
- The pre-commit hook checks only what a commit can affect: lint and tests of the changed Go packages and of every package that imports them, found from Go's import graph rather than from paths. A commit of docs or requirements alone runs no Go step, but still builds the docs and runs the staleness gate and kibi's staged check. A change every check reads (module files, lint or task configuration, tools, scripts, contracts, generated code, embedded assets) or one the selector can't place runs the full check. When in doubt, full. A merge is checked like any commit, from its diff against its first parent.
- The selector is a tested Go tool, and every hook and CI run prints what it selected and why; the hook also prints each step's time and the total.
- Downloads CI makes (tool installs, test assets, release manifests, npm packages, the cosign installer) are retried on a server error or a dropped connection and never on a client error, and the pinned tools are cached by their versions; checksums stay as strict as before ([pipeline.md](pipeline.md#download-retries-and-the-tool-cache)).

## Commits and PRs

- Conventional Commits; release notes are generated from them **(P)**.
- Every commit carries its author's DCO sign-off, `git commit -s` (D-5): the `commit-msg` hook refuses one without it, and CI checks pull requests and every push to `main`.
- One concern per PR. The PR says which requirements or decisions it implements and how it was verified.
- Never bypass hooks, and never skip, disable or quarantine tests.

## CI and environments

- CI runs on GitHub Actions **(P)**: the same checks as the hook, in full, end-to-end tests on k3s plus kind (D-12), and multi-arch images with an SBOM, signed with cosign (D-17).
- CI builds, signs and publishes only the images whose binary's dependency closure, Dockerfile or shared build inputs changed; an unchanged image keeps the digest signed for an earlier commit, tagged for the new one once its signature verifies **(P)**, so the demo always deploys a signed digest. A pull request of docs or requirements alone skips the end-to-end and PostgreSQL jobs. Every push to `main` runs the whole suite, and a release builds every image.
- The Ask box bench (D-217) runs outside `task check` and CI's pull-request jobs: by hand and every Monday on `main`, within a fixed budget, with the secret `OPENROUTER_API_KEY` ([pipeline.md](pipeline.md#the-ask-box-bench)).
- Demo and test environment: a Hetzner machine running k3s, deployed by the pipeline from `main` and from beta releases. It holds synthetic data only: never real broker credentials or portfolio data (GR-12).
- Deploy credentials live in a protected GitHub Environment, never in the repository **(P)**.
- Creating, reaching, deploying to and destroying the demo machine: [demo.md](demo.md).

## Releases

Modelled on OpenClaw: calendar versions, release channels and a separate release workflow.

- Product versions are `YYYY.M.N`, with pre-releases `YYYY.M.N-alpha.K` and `YYYY.M.N-beta.K`. Tags carry no `v` prefix, because Go would read a root tag `v2026.11.0` as major version 2026 of the module **(P)**.
- Channels: `alpha` and `beta` are pre-release channels, published the same way: a GitHub pre-release, deployed to demo. `stable` is a GitHub release. The first release is an alpha.
- Every release, an alpha included, ships signed images and the bootstrap install with the CRDs, every image of ours in it pinned to the digest that was signed; the third-party images it runs, such as SpiceDB's (D-164), stay pinned by tag and digest in `deploy/`, never by tag alone, and are checked to be pinned rather than signed by us, and against their publisher's own signature where the publisher signs them. The Job that generates the platform's credentials runs from the core's image (D-216), so it adds no third-party image. An end-to-end test installs OpenFief from that bundle.
- The bootstrap install brings its database by default: CloudNativePG's release manifest, pinned by sha256, and a minimal `openfief-db` cluster the owner can edit (D-14). An owner whose cluster already runs CloudNativePG skips its part.
- Until the first beta, the read API and the plugin contracts may break between releases: a breaking change is marked breaking and listed in the release notes, and needs no author decision. Stored data is migrated from the first alpha on (D-161).
- Every release also ships the `openfief` CLI for Linux and macOS on amd64 and arm64, signed with cosign and with an SBOM (software bill of materials), since installing OpenFief starts with it (D-80).
- Every release also ships the read API's OpenAPI document (D-6), generated from the release's own protobuf, and the docs site publishes the one generated from `main`, so a script's author needs no checkout to read the contract.
- The release workflow is started manually, does a dry run before it publishes anything, and only the author releases.
- A release starts only from a commit whose CI run on `main` finished green; the workflow stops otherwise ([pipeline.md](pipeline.md#releases)) **(P)**.
- After a release, move `UPGRADE_LATEST` in [Taskfile.yml](../../Taskfile.yml), with its CloudNativePG manifest's version and sha256, to it, so the end-to-end suite upgrades from the release owners now run ([pipeline.md](pipeline.md#jobs)) **(P)**.
- The release workflow adds the first-party plugins to the catalog (D-88) in a commit on a `release/<version>` branch, builds the operator and CLI from that commit and tags it, then opens a pull request that brings it to `main`. The author reviews the signed digests before they reach `main`, and `main` needs no exception to its protection. The repository must allow GitHub Actions to create pull requests.
- The same commit sets the install guide's `VERSION=` to the version being released, so the tag, the bundle and `main` give owners one version; the release check fails when the guide names any other **(P)**. A command the guide gives an owner changes only in the commit of the release whose CLI supports it, since the docs site publishes `main`'s guide to owners of the latest published release **(P)**.
- The dry run installs with the catalog the release will publish, the previous releases' entries included, so a command that only breaks once a name has several versions fails before anything is published **(P)**.
- Stored data (D-161): from the first release on, every change to what is stored ships with a migration of what is already stored, in the context's own numbered migrations. An end-to-end test upgrades the first published release in place to the checkout's bundle on every change that can affect it, so a migration that fails on what an owner stored, or a cutover that runs twice, is found before a release ([pipeline.md](pipeline.md#ci-on-pull-requests-and-main)); the install guide's "Upgrade" section is the procedure it follows. Before it, a change to the schema still ships as a migration, but nothing already stored is converted: an installation may need data entered again, and the demo reseeds itself whenever the loader changes ([demo.md](demo.md#demo-data)).
- Each release re-reviews the treasury bond early-redemption fee table (D-97, [fees.go](../../internal/jurisdiction/pl/fees.go)): the issue letters of every series sold since the month it was reviewed through are read at the ministry's letter search, a row is added where a type's fee changed, and `FeesReviewedThrough` moves to the last month read, with the research note (R-28) updated. Until then a series sold later carries its type's latest reviewed fee as assumed, and each one held asks the owner to confirm it.
- Contracts and SDKs use SemVer, independent of the product version. The Go SDK is tagged `sdk/go/vX.Y.Z`, as Go requires for a submodule **(P)**, and `buf breaking` gates every SDK release **(P)**.

## Dependencies (P)

Pin exact versions and commit lockfiles. Every new dependency needs a reason in its PR. Renovate proposes updates.

## Definition of done

- The affected checks pass locally (`task check:commit`, which the pre-commit hook runs), and CI, which runs the whole `task check` and the big suites, is green on the change before it reaches `main`.
- New behavior has a kibi requirement with its scenario and test linked.
- New domain terms are in [the glossary](../glossary.md).
- The pages covering the changed code are updated, or the commit says why not in a `Docs-Unchanged:` trailer ([docs.md](docs.md)).
- New decisions are in DESIGN.md.
