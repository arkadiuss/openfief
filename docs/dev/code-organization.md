# Code organization

Organized by domain, following DDD (domain-driven design). Names come from [the glossary](../glossary.md). Rules without a marker are the author's; **(P)** marks a Claude Code proposal awaiting the author's approval.

## Bounded contexts

| Context | Owns | Milestone |
|---|---|---|
| `ledger` | Accounts, ledger accounts, transactions, postings, instruments, holdings, lots, balance assertions | M0 |
| `valuation` | Prices, index levels, FX rates, bond series and statutory valuation, valuations | M0 |
| `ingest` | Institutions, connectors' ingest paths, import batches, mapping broker data to the ledger, and the account settings connectors read, such as the bond payout setting (D-135) | M0 |
| `views` | The read API and view plugins (built-in UI, Ghostfolio), and the services behind the pages where the owner changes, kills or sells out a fief, which call the other contexts' use cases | M0, the fief services M1 |
| `plugins` | The operator: Plugin, Grant, manifests, egress allow-lists, image verification | M0 |
| `identity` | Owner, passkeys, script tokens, plugin identity | M0 |
| `attention` | Attention items: their kinds, subjects, states and history, the checks that raise and clear them, and the outbox of their changes (D-130, D-131); schema `attention` | M0 |
| `portfolio` | Sleeves, the model portfolio and its targets, backtest and max drawdown, its drift from the real portfolio and the maintainer's runs, notes and proposals (D-204) | M0 (model portfolio optional), the maintainer M3 |
| `jurisdiction/pl` | Polish rules: bond terms, tax wrappers; later PIT-38 | M0 (bonds) |
| `thesis` | Draft theses: the statement, instruments, horizon, invalidation conditions and sources of a thesis the owner saved from the Ask box's suggestion, every version kept, with no agent, fief or lease and no lease size (D-229); owner-only, T1 data (D-206); schema `thesis` | M0 |
| `modelrouter` | The one switch for agents and models, each role's primary model and fallbacks, the data tiers and the models allowed per tier, the model-provider plugins' contract, and the audit entry of every model call (D-205, D-206, D-211, D-212); schema `modelrouter` | M1 |
| `ask` | The Ask box's conversation with its model, in the core (D-231): the role's instructions, the read-only tools it runs with the asking person's session, the data tier of each piece, the limits of a question and the structured answer; it stores nothing, so it has no schema | M0 |
| `orchestration` | When a fief's agent wakes (D-260): each fief's wake schedule and its cap on event wakes, the events its agent is told of, and every wake with its cause and end; later the agents' lifecycle; schema `orchestration` | M1+ |
| `fiefs`, `execution` | Leases and their rules; intents, the policy that checks them, orders and fills. Both tell `cmd/core` what happened, which writes it to the audit log of `identity` | M1 |

**Context map.** `ingest` writes to `ledger` and `valuation` through their app APIs, and reads `plugins` for what a connector's signed manifest declares. `valuation` reads `ledger`. `portfolio` owns sleeves and which account is in which sleeve, and reads `ledger` and `valuation`; `ledger` knows nothing of sleeves. The maintainer in `portfolio/app` reaches the model router, the holdings the views read, the attention items, the audit log and the job queue only through its own ports, which `cmd/core` wires, so `portfolio` imports none of `modelrouter`, `views`, `attention` and `identity`; its River job (`portfolio/jobs`) rides on the revaluation client in `valuation/postgres`, which `cmd/core` configures. `views` reads `ledger`, `valuation`, `portfolio`, `attention`, `ingest` (accounts' connectors and statement uploads), `plugins` (the installed plugins) and `identity` (the authorizer, D-163). The Ask box's answerers, which the built-in UI's Ask box and the core's MCP server share, live in `views/app/answer`, an `app` package both may import, never in the UI. `ask` runs the Ask box's conversation (D-231): it calls `modelrouter`'s app and reads through those answerers, so it reads `modelrouter` and `views` and only `cmd/core`, the bench and the built-in UI's tests import it. `attention` reads `ledger`, `valuation`, `ingest` and the jurisdiction pack through ports in `attention/app` for its checks; a context that raises items itself, such as `valuation` for an instrument to classify (D-132), declares its own port, which `cmd` wires to `attention`'s items. `jurisdiction/pl` is pure rules, used by `valuation`, `ingest`, `views` and `attention`. `plugins`, `identity`, `modelrouter` and `thesis` depend on no other context: `modelrouter` reaches model-provider plugins through its `Providers` port and writes its audit entries through its `Auditor` port, which `cmd/core` wires to the plugins' Services and to `identity`'s log; `thesis` is separate from `portfolio`, since a draft belongs to no sleeve, and writes its entries through its own `Auditor` port and checks the owner through its own `Owners` port, which `cmd/core` wires to `identity`. A text an agent proposes (D-301) it reads through its `Proposals` port and the fief's thesis through `FiefTheses`, which `cmd/core` answers from `orchestration`'s and `fiefs`' stores. **(P)** `fiefs` reads `ledger`, for the cost of a fief's holdings' lots, and `execution` reads `ledger` and `fiefs`, for an intent's instrument and the fief and reservation it names; both follow D-239 and D-249. `execution/app` uses `fiefs/app`'s records and events and reaches the fiefs' store through a port, so that an intent and its reservation are stored in one transaction (D-241). `cmd/core` migrates both schemas and reads their stores for the owner's pages of fiefs, through the ports of `views/app/fiefview`, so `views` imports neither. With trading on it also wires what changes a fief and sends its orders. Their integration tests are in `cmd/core`, over the core's joined pool. `execution/app/simbroker` is the simulated broker of D-233, and `execution/brokertest`, a broker whose fills a test scripts, is test support of `execution`. **(P)** `orchestration` reads `fiefs`, for a fief's state and the kills over its agent (`Fiefs.CheckWake`, D-275), and `thesis`, for the horizon its default schedule follows (D-260); what happens in the other contexts reaches it as an event `cmd/core` hands it, so none of them imports it. It reaches the model router's switch, the trading calendar, the audit log and whatever runs an agent through its own ports, which `cmd/core` wires with trading on. `orchestration/runnertest`, a scripted runner that wakes no agent, is its test support. Dependencies never point the other way. A tiny shared kernel `internal/kernel` holds money, currency, quantity and date types. An architecture test enforces it ([Architecture tests](#architecture-tests)).

## Layout (P)

```
cmd/<binary>/            config, adapters, start; cmd/core also joins the contexts in one transaction
internal/<context>/      domain: types and pure functions (package <context>)
internal/<context>/app/  use cases; ports (interfaces) declared here, by the consumer
internal/<context>/<adapter>/   postgres, connectapi, nbp, ibkrflex, ...
internal/kernel/         shared kernel: money, currency, quantity, date. Pure.
proto/openfief/<context>/v1/    contracts (Apache-2.0, own LICENSE file, D-5)
sdk/go/, sdk/ts/         plugin SDKs (Apache-2.0, own LICENSE file, separate modules)
plugins/<name>/          first-party plugins, built on the SDK
deploy/                  CRDs, bootstrap chart
test/e2e/                end-to-end suites (local k3s)
tools/<name>/            development tools, never shipped (docs generator)
site/                    the docs site: Hugo config, theme, site-only pages (docs/dev/docs.md)
```

## Rules

**Domain packages (`internal/<context>`):**
- Pure functions over values. No I/O, network, database, logging, globals, goroutines or `context.Context`.
- No `time.Now()` or randomness: take the date or seed as a parameter.
- Business failures are returned errors with typed values, never panics. One the owner can meet carries what the owner reads of it: a sentinel is a `kernel.RefusalError`, and a case that knows more gets its own text with `kernel.Refuse` ([Kernel](../concepts/kernel.md#what-the-owner-reads-of-an-error)).

**Money (P).** Never `float64` for amounts, prices, rates or quantities. Use the kernel's decimal-backed types, and every amount carries its currency.

**Layering:**
- A context's Kubernetes API types (`internal/plugins/operator/v1alpha1`, its CRDs) are a contract, like `proto/`: the context's adapters and `cmd` may import them.
- `app` imports domain packages.
- Adapters import `app` and domain packages.
- Only `cmd` imports adapters.
- A context never imports another context's adapters or reads its tables: each context owns its schema **(P)**.
- Enforced by lint (`.golangci.yml`) and by the architecture tests.

**Plugins.** A plugin, first-party ones included, imports only `sdk/go`, never `internal/`. What a connector needs to build a delivery lives in the SDK, so our own plugins prove the SDK is enough. An architecture test enforces it.

**Interfaces.** Declare an interface where it's consumed (in `app`), keep it small, and return concrete types.

**Anti-corruption.** Broker and vendor formats are parsed and translated in their adapter or plugin. Domain code never sees an IBKR, XTB or Ghostfolio shape.

**Support packages.** `internal/demo` holds the synthetic demo dataset and is no context: it imports domain packages only, and only `cmd` and the benches import it. `internal/kernel` is the shared kernel above. A *bench* is a development tool under `tools/` that drives the product's own code and the demo dataset to grade it, never shipped: the Ask box bench (`tools/askbench`, [Models](../concepts/models.md)). Like `cmd` it may import adapters and the datasets, and nothing imports it; it is the only package that imports goeval (D-218), and only the packages of goeval that need nothing but the standard library.

**Banned packages.** No `util`, `common`, `helpers`, `models` or `types`. Find the context the code belongs to.

**Generated code** lives in `gen/` directories and is never edited by hand.

**Secrets and data.**
- Never log amounts, holdings, account numbers or tokens. Log internal IDs only (GR-12, UC-0).
- Fixtures use synthetic data only.

**Requirements.** Every behavioral function is owned by a kibi requirement ([kibi.md](kibi.md)).

**New context.** Add it to the table above and its terms to the glossary, and get the author's OK. Contexts are design decisions, not refactors.


## The composition root

`cmd/core` is the composition root: the one place that builds each context's adapters and hands them to one another. It holds flags and config, pools, construction, the transaction that joins the contexts' stores, start and stop, and the integration tests over the joined database. It decides nothing.

It holds more than that today. Ports are declared by their consumer, so code that answers one context's port from another's data has a home in neither, lands in `package main`, and brings its rules along. Each kind of it has a home:

| What grew in `cmd/core` | Such as | Where it belongs |
|---|---|---|
| A decision: a rule, a derivation, or what follows from an event | Which cash backs a lease (`fiefcash.go`), which close values a fief (`fiefvalue.go`), what an agent is told of (`wakeevents.go`) | The `app` package of the context that owns the decision, or its domain package when it is pure |
| A loop with state | `drawdownwatch.go`, `intentdriver.go`, `tradingloop.go` | That context's `jobs` adapter, as `orchestration/jobs` and `portfolio/jobs` are |
| A translator: it reads one context to answer another's port | `fiefturnover.go`, `fiefprices.go` | It stays, named in a list (below) |
| What a page is composed of | `fiefpages.go`, `fiefwaiting.go`, `fiefchoices.go` | `views/app/fiefview` |
| The demo's market and simulator | Built inside `newTrading` | Handed to `newTrading` from outside, as a real broker will be |

**Ports ask for facts.** A port asks another context for what that context owns: an account's transactions, a sleeve's role. What the consumer makes of it is the consumer's use case. A port that asks for the consumer's own answer, as `SleeveCash` asks for the cash a lease may be backed by, leaves the derivation with no owner.

**Facts of one moment.** Where an answer needs several facts that must be of one moment, the use case says so. It reads them in the caller's transaction and in a stated order, as the ledger is read before the booked fills, or one port returns them together. The integration tests that pin such a moment stay in `cmd/core` and pass unchanged when the code moves: a table test cannot see it.

**Translators.** A translator reads one context to answer another's port. It converts types and decides nothing: it holds no rule and joins no two contexts' data into an answer. Translators stay in `cmd/core`. The architecture test's exceptions name each one with the port it answers, the context it reads and the reason, so a new coupling between contexts is a line that someone reviews.

Once the decisions have moved, the translators are counted, and the author decides then whether they move out too. **(P)** If they do, each becomes an adapter of the context whose port it answers, in a package that imports the context it reads along a context-map arrow, as `execution/postgres` imports `fiefs/app`. The author allows each arrow. Identity imports no other context, so it is open to every context's translator; attention reads the ledger, ingest and valuation, so it gets arrows only from the contexts it does not read. The new arrows are tracked apart from today's, which go on saying what a context's domain and `app` packages may import.

**Architecture tests.** Two tests guard it. Each starts from a baseline of today's breaks, which only shrinks:

- No type in `cmd/core` implements an interface that a context's `app` package declares, unless the exceptions name it. The test sees neither a port that is a function, such as `Told` in `execution/app`, which a closure answers with no type, nor a rule written as a plain function. It says so; the first it may count later, and the second shows in the count below.
- Nothing in `cmd/core` computes with or compares money, quantities or decimals, the demo's files aside.

CI also prints two counts for `cmd/core`: its lines outside tests, and its functions that branch or loop three times or more. Its lines have no ceiling, since wiring a new context adds honest ones; the second count is the one that should fall.

**Order.** Three steps come before agents with models are built: the tests, so the count can only fall; `newTrading` taking its market, connections, closes and calendar from outside; and typed kinds for the events, with the wake events moving to `orchestration`. The rest runs alongside that work: cash and values, the pages and the loops, whose rules get table tests in their context. Then the translators are counted. Each step changes no behavior.

## Architecture tests

Lint checks what one file does; architecture tests check how the code fits together, from the whole repository's packages, types, SQL, contracts and tests. They live in [tools/archtest](../../tools/archtest/doc.go) and run in `task check` with the other Go tests (`go test ./...`), and in the pre-commit hook whenever a change can affect them. Each rule they enforce is stated above or in [testing.md](testing.md), and a failure names the rule and this section:

- **Context map.** No context imports another that the map doesn't name, and `kernel` imports no context. Every package under `internal/` belongs to a context in the table, or is the demo dataset (`internal/demo`, [demo.md](demo.md)), which is not a context: it reads only domain packages and only `cmd` and the benches import it **(P)**.
- **Layering.** A domain package imports only the kernel, its own context's domain and the domains the map allows; an `app` package imports domain and other contexts' `app` packages, never an adapter; no context imports another context's adapters; only `cmd` and the benches import adapters (and only `cmd` imports `cmd`). An adapter is everything below `internal/<context>/` other than `app`; its own subpackages, such as `cosign/cosigntest`, count as the adapter.
- **Plugins.** Nothing under `plugins/` or `sdk/` imports `internal/` or `cmd/`.
- **Schemas.** A context's SQL, in its migrations and in its packages' query strings, names only its own schema; `valuation` also owns `river`, River's job queue (D-36), and `execution` also owns `simbroker`, the records of its simulated broker, which is a broker outside the ledger (D-233). SQL comments don't count.
- **Money.** No `float32` or `float64` in domain, `app` and kernel packages, and no `float` or `double` field in the contracts under `proto/`. Code that only draws, such as chart coordinates, is listed by package.
- **Pure domain.** No `go` statements and no package-level variables other than errors, compiled regular expressions (and `_`) in domain and kernel packages, beyond what depguard and forbidigo already ban.
- **Privacy (GR-12).** No logging call (`log/slog`, `log`, logr, logrus) takes a value of a money, quantity, decimal, price, FX rate, ISIN or script token type as an argument, or an error, whose text may quote one: an error is logged through a `LogSafe` function, such as `kernel.LogSafe`. Attribute constructors, `fmt.Sprint*`, `.String()` and `.Error()` are looked through. A string holding an account number or a token has no type to tell it apart, so review still owns those.
- **No network in transactions.** No PostgreSQL adapter, a package named `postgres` below `internal/`, which is the code that runs in a change's transaction, imports `net/http`, a Connect or gRPC client (SpiceDB's included) or the Kubernetes client. A change that needs a connector, a model provider, SpiceDB or the cluster asks before its transaction opens, in a use case, or defers the call until it has committed ([Identity](../concepts/identity.md#no-network-call-inside-a-change)); the clients `cmd/core` builds refuse a call made inside one at run time, which covers what an import can't see.
- **Approvals of a fief are taken.** No file outside tests that imports `fiefs` or `execution` names `Approvals.Use` of `internal/identity/app`. It holds the approval before the change's own records, and every change of a fief holds the fief first and the approval last, so a kind about a fief that used it could wait for another change in a circle. Its taker (`ApprovalRules.Taker`) uses the approval up instead ([Fiefs](../concepts/fiefs.md)).
- **Banned packages.** No package, test-only ones included, named `util`, `common`, `helpers`, `models` or `types`.
- **Stable tests.** No `time.Sleep` and no `Skip` in tests, outside a listed few that wait on something outside the process or need a tool a contributor may lack, each with its reason.
- **Ask box bench.** Only a bench (`tools/askbench`) imports goeval (D-218), tests included, and only `goeval/api`, `goeval/heuristic` and `goeval/openai`, which need nothing but the standard library: the root package, `gemini`, `llmjudge` and `embedding` bring the Gemini and Google Cloud client libraries into every build of the module.
- **Test broker.** Only tests import `internal/execution/brokertest`, the broker whose fills and faults a test scripts and which forgets everything when the program stops. The product's simulated broker is `internal/execution/app/simbroker` (D-233).
- **One place for trading.** Only `newTrading` in `cmd/core/trading.go` makes a `BudgetLedger` or a `Gateway` of `internal/execution/app`, outside tests: it gives them the audit log, each fief's own rules and the comparison with the broker (D-248, D-250), and nothing at run time would show that another one lacks them.
- **No port answered in the composition root.** No type in `cmd/core`, tests aside and the files built with `demohistory` included, implements an interface that a context's `app` package, its subpackages included, declares ([The composition root](#the-composition-root)). An interface with no method, a generic one and an alias of a type are not looked at. The exceptions name the wiring that stays and the translators; the baseline holds the rest. A line names the type and every such interface it implements, so a type that comes to answer one more fails until its line says so. The test sees neither a port that is a function nor a rule written as a plain function.
- **No amounts worked in the composition root.** Nothing in `cmd/core` computes with or compares money, quantities or decimals: of the kernel's three types it only calls `Amount`, `Currency`, `Decimal` and `String`, and compares no two with `==` or `!=`. The demo's files are left aside, since they make up synthetic data and play the demo's past, and none runs on an owner's own data (D-68, D-300): `demohistory.go`, `demomarket.go`, `demoprices.go`, `pastplayer.go`, `playedacts.go`, `playedagent.go`, `playedowner.go` and `playedyear.go`. The test does not see arithmetic that another type's method does for `cmd/core`.
- **Public texts of errors.** What the core sends of an error is a `kernel.PublicText`, written for whoever made the call ([Kernel](../concepts/kernel.md#what-the-owner-reads-of-an-error)): under `internal/` and `cmd/`, and in the connectors that take the owner's files and entries (`ibkr-flex`, `pl-treasury-bonds`, `xtb`), outside tests, `connect.NewError` takes nothing else, no public text is made from an error's own text, and the texts of a sentinel (`kernel.RefusalError`) are constants. A plain `errors.New` sentinel isn't wrapped after one with a public text (`"%w: %w"`), directly or as what a called function returned, because the owner would read the category's text about something else: give the reason a public text of its own. `internal/identity` is left out of that last check, since it answers with the text of an error's class on purpose. So no chain of wrapped errors reaches a page, whatever the code wraps.
- **Core without the UI.** `cmd/core` and the packages below it, tests included, never import `internal/views/ui`: the core serves the read API and MCP and links none of the page's templates, assets or design system, so its image holds only what it runs. What the core and the page both need, the Ask box's answerers behind the MCP tools, is `internal/views/app/answer`, which imports only the kernel and the read API's generated contract.
- **No OTLP exporter in a plugin.** No package under `plugins/`, none of a view plugin's own packages (`internal/views/ui`, `internal/views/ghostfolio`) and nothing in the SDK but `sdk/go/telemetry` imports an OpenTelemetry exporter (`go.opentelemetry.io/otel/exporters/...`), tests included, or in its code the SDK's providers (`go.opentelemetry.io/otel/sdk/...`; a test may read what the code measures with the SDK's in-memory readers): a plugin imports the API, such as `go.opentelemetry.io/otel/metric`, and sends its metrics to the core through `openfief.StartMetrics`, which the core exports through its allow-list, so no plugin reaches a collector (D-172, [Send traces to a collector](../guides/tracing.md#plugins)).
- **Catalog-independent tests.** The embedded plugin catalog (`internal/plugins/catalog`, D-43) grows with every release (D-88), so no test pins it: a test never compares the number of `catalog.Load()` entries with a literal, never picks an entry by a literal index, and never spells out a digest the catalog pins; a test that inspects what a function of its package returns, when that function reads the catalog, derives its expectation from `catalog.Load()` too, directly or through a helper. Checking only the error is fine **(P)**.

A rule that the code breaks today starts with those breaks listed in a checked-in baseline, [tools/archtest/baseline.txt](../../tools/archtest/baseline.txt), each with its reason; the few breaks a rule allows for good (the listed tests, drawing packages) are in [exceptions.txt](../../tools/archtest/exceptions.txt). A break is named by a stable key (an import edge, a package, file or function), never a line number. The test fails on any break neither list names and on any listed break that no longer happens, so the baseline only shrinks, both lists stay exact, and neither is ever edited to get green: fix the code, and delete the line in the same change.
