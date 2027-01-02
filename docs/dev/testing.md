# Testing

Rules without a marker are the author's; **(P)** marks a Claude Code proposal awaiting the author's approval. Every test must be stable and runnable locally.

## Levels

| Level | What | How |
|---|---|---|
| Unit | Domain logic | Pure functions, small table-driven tests |
| Integration | Adapters against real protocols | HTTP with [hypert](https://github.com/areknoster/hypert) record and replay; Postgres in a disposable container **(P)** |
| End-to-end | The full flow on Kubernetes | A local k3s (native or k3d) |

## Unit tests

- Domain code is pure functions ([code-organization.md](code-organization.md)), so unit tests need no mocks.
- One behavior per table, with small named cases in the [glossary's](../glossary.md) terms, run in parallel.
- Compare with go-cmp; no assertion framework **(P)**.
- Ledger invariants (postings sum to zero per currency; FIFO consumes the oldest lot first) also get property-based tests **(P)**.
- Parsers, such as the XTB export, use golden files built from synthetic exports.

## Integration tests

- Committed HTTP tests always replay; recording is never left on in committed code.
- Recordings are committed with their test, and replay checks each request against its recording.
- Recording is a deliberate, manual act: follow the `hypert-recording` skill.
- hypert sanitizes requests only, so responses must be scrubbed too, or recorded only against paper, demo or public endpoints.
- A recording never contains an account number, holding, amount or token from a real account (GR-12).
- Each Postgres test gets a fresh database with all migrations applied **(P)**.

## End-to-end tests

- They run the real system on a local k3s: the bootstrap install, the operator, the plugins and a real Ghostfolio.
- External institutions are fixture servers in the cluster; end-to-end tests never call a real broker.
- `task e2e` refuses any kubeconfig context that isn't local **(P)**.
- Each end-to-end test verifies a kibi scenario.
- Each feature people see has a journey: a scenario for first use from a fresh install ([guidance.md](guidance.md)). Its test reaches the feature's first result by following only links and buttons the pages offer, and runs a CLI command only when a page printed it.
- An end-to-end test follows the owner's first run: the `openfief` CLI built from the commit installs the UI plugin and enrolls the first passkey. Only downloading the CLI from a release stays outside the suite.
- The end-to-end suite installs the demo with its agent, simulated broker and history on, and starts no test before that history is played: a passkey or a fief made earlier stops the run that plays it. One test has an agent of its own trade in a pod until the owner kills it (`TestAgentTradesUntilItIsKilled`); at a weekend the simulated market is closed, so then its orders are cancelled by the kill instead of filled.
- An end-to-end test upgrades the first published release in place to the checkout's bundle: the real release, downloaded and verified with cosign as the install guide says, installed with its commands, seeded with the synthetic demo dataset by its own loader, upgraded with the guide's "Upgrade" section, and checked row by row by content hash, so it needs `gh`, `cosign` and `kubectl` and the network (`task e2e:upgrade`). The same test also upgrades from the newest release (`task e2e:bundle`), whose exceptions are fewer.
- End-to-end tests log in with a real passkey ceremony: they drive the browser at `http://localhost` through a port-forward and use the browser's virtual authenticator. No flag weakens the product's origin check for tests.
- Plugin images reach the operator from a throwaway registry on the cluster's Docker network, read over plain HTTP: go-containerregistry allows HTTP to a private address, and the nodes pull with `ctr --plain-http`. The image's digest and its signature (D-56), from a key made for the run and trusted through `openfief-trusted-signers` (D-45), are what make it trustworthy, not TLS. No operator flag or setting exists for the tests.

## Model checks

- The Ask box bench (`task ask:bench`, [Models](../concepts/models.md)) calls a real model, so it is no test and no part of `task check`: it runs by hand and weekly in CI ([ask-bench.yml](../../.github/workflows/ask-bench.yml)). Its own code is tested like any other: scorers by table tests, the runner, the report, the budget and the exit codes against an `httptest` server that plays the model, and no test calls a model. The opinions set (`task ask:bench -- -opinions`, D-225, D-229) is the same harness over its own pending cases and is tested the same way, with the box's copy of the thesis rules held against the thesis context's.

## Browser checks

- The built-in UI's browser check (`task ui:browser`) runs in CI on every change that can affect the UI: phone and desktop widths, light and dark themes, no sideways scroll, installability and the service worker. A release needs it green.

## Fuzzing

- A reader of a file or a message that someone else wrote has a Go fuzz target, such as the paste of bond lots, a broker's export or an agent's order. Plain `go test` runs its seeds alone; `task fuzz PKG=<package> FUZZ=<target> TIME=60s` searches from them. No job runs the search. An input it finds becomes a table case beside the fix.

## Stability

- Packages that run goroutines also pass under the race detector: `task test:race` runs `go test -race` on the egress proxy, the operator, ingest/app, identity, modelrouter, ask, fiefs, execution, orchestration, the Go SDK, valuation/postgres and cmd/core, and CI runs it as its own job. A new package with goroutines joins its list in the Taskfile.
- No sleeps: wait on conditions, with a deadline.
- No wall clock: inject the date.
- No unseeded randomness, no network in unit or replay tests, no dependence on test order.
- A test that reads a file outside its package names it with a literal relative path, such as `"../../deploy/crds"` or `filepath.Join("..", "..", "deploy")`, and a script test names repository files as `$root/<path>`, so the pre-commit hook reruns it when that file changes **(P)**.
- A flaky test is a bug: fix the cause. Never skip, disable, retry-loop or quarantine a test to get green.
- Test behavior through public APIs; don't test private helpers or mock what you own.

## Traceability

Tests that verify a kibi scenario are linked to it ([kibi.md](kibi.md)). Coverage percentage is not a target; requirement coverage is.

Each kibi test record declares its level as `verification_scope`, decided by what its test files run, never by what it would be convenient to count:

| `verification_scope` | The test runs |
|---|---|
| `unit` | in-process only: pure functions, in-memory fakes, client-go fakes, `httptest.ResponseRecorder`, golden files |
| `integration` | something real outside its own memory: PostgreSQL (`task test:pg`), an HTTP server or listener it starts (`httptest.NewServer`, a Connect server, a test registry), hypert recordings, envtest's API server, or a script test in `scripts/tests` |
| `end_to_end` | `test/e2e` on a real local cluster, and nothing else |

A record whose test touches both levels takes the higher one. Only end-to-end records carry a proof contract, and `task e2e:prove` runs them through `kibi prove`.
