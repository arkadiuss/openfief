# Proposals: platform (M0 details)

Not decided. When the author decides an item, it moves into [DESIGN.md](../DESIGN.md) as a decision and leaves this file.

- **[P-3] Any Postgres.** Besides CloudNativePG (D-14), accept any PostgreSQL through a connection string, so D-12's "any conformant cluster" holds for managed databases too.
- **[P-6] Bootstrap install.** One small Helm chart or plain manifest installs the CRDs, the operator and the egress proxy. Everything after that is a `Plugin` and its `PluginGrant`.
- **[P-7] Built-in UI stack.** Server-rendered Go templates with htmx, a small chart library served locally (no CDN), a strict CSP, and no JavaScript build chain.

## Plugin contracts for M0

Interface outlines, not code. Every plugin also follows D-11, D-13, D-16, D-17, D-27 and D-32.

- **[P-8] Connector contract.**

  | Aspect | Outline |
  |---|---|
  | Purpose | Bring broker, registry or data-source data into OpenFief. The connector serves the service and the core calls it (D-49). Execution connectors (M1) also carry orders. |
  | Manifest | Institution, version, capabilities (read holdings, read transactions, statement import with file formats, market data; later execute live and execute paper), authentication method. |
  | Read operations | List accounts. Get a holdings snapshot as of a date. Get transactions and tax lots since a date. Import a statement file into normalized transactions. Get quotes and reference data (data connectors). |
  | Normalization | Instruments by ISIN where available, plus venue symbol. Every amount with its currency. Every record tagged with its source and the institution's own ID, so re-imports are idempotent (D-18). |
  | Failure | Errors mark the data as stale, never as zero. |

- **[P-9] View contract.**

  | Aspect | Outline |
  |---|---|
  | Purpose | Present the canonical record somewhere else; never write back (D-2). |
  | Manifest | Target system, egress hosts it needs (such as the user's Ghostfolio URL), secrets (such as the Ghostfolio security token), sync interval. |
  | Reads | Only the public read API (D-6). |
  | Writes | Only to its own target system. |
  | Ghostfolio | Reconcile loop per D-4 and D-64. Bonds become manually priced assets. |


## Guidance in the built-in UI

The texts, the look and the checks are in [dev/guidance.md](../dev/guidance.md).

- **[P-114] Every place that can be empty says what is missing, why, and what the reader can do next.** A place with nothing to show names one of five reasons, and the reason decides its look and who acts: *loading* (work under way that ends by itself; nobody acts), *off* (a switch is off; the owner gets a link to the setting and a viewer reads that only the owner can change it), *not set up* (a step is missing; the owner gets one named next step), *needs you* (something stopped and won't recover by itself; it is also an attention item, D-130) and *empty* (nothing is there, and that is fine).
- **[P-115] Loading is a state the pages show.** A connector that is still delivering its history reads as *Loading* with the day delivered through, on the Plugins page, on the accounts it feeds and on the Overview, and no percentage, since no total is known. An account or a total valued through an earlier day (D-36) says which day and why, and a total names the accounts it leaves out. In the Inbox (D-192), work that clears by itself is listed in a group of its own, is never counted, and takes no acknowledge or resolve. Loading becomes *needs you* after three failed syncs in a row or when a sync is an hour overdue.
- **[P-116] The Ask box says why no model answers.** A free question that no model can take gets the reason and, for the owner, a link to the exact setting: agents and models are off (D-212), the Ask toggle is off, no model plugin is installed, no model is chosen for the Ask box, the model's tier isn't allowed, the model failed, or its budget is used up. A viewer reads the fact and that only the owner can change it. The commands (D-194) stay on offer in every case and are drawn from the person's own accounts and open items. While no model answers, one line under the field says so.
- **[P-117] Two Ask commands that guide.** Beside D-194's set, the Ask box answers *What's next?* with the steps this install still lacks, and *How do I {task}?* with the steps of one task from a fixed list, the done ones ticked and the next one with its button. Both come from the install's own state through the read API and need no model, so they work while models are off.
- **[P-118] An account knows how its data arrives, and every page on the way says the next step.** Adding an account (D-72, D-73) starts from where its data comes from: one choice per installed connector that can feed an account, and no institution ID typed by hand. An empty account's first tab says how its data arrives and offers that one step: enter lots, upload a statement (D-109), wait for the first sync, or connect a connector. The account's entry action sits in its head on every tab. While accounts exist and none has data, the Overview lists each account with its next step in place of an empty total and charts, and the setup wizard's last step does the same.
- **[P-119] Lots entered in a row.** After a bond lot is added (D-9), the form stays open and keeps the purchase day, and the new lot is marked as waiting for its first valuation. Later, a box takes many lots at once, one a line, and shows them as a table to confirm before anything is booked.
- **[P-120] A connector declares what guidance needs.** Its manifest names each institution as people read it, and says how it feeds an account: by sync, by statement files, or by entries the owner makes by hand and of which kind. The core owns the form of each kind; the plugin only names it. It may add one sentence on what the owner does and a hint on where to find the data: plain text with a length cap and no links, shown framed as the plugin's own words. No address comes from a manifest; a link to a plugin's guide shows only for a plugin signed by the OpenFief release (D-56) and leads into the official docs. With this the UI treats no plugin by name.
- **[P-121] What the read API tells the pages.** For each connector instance: whether it is loading, current or stopped, the day delivered through, since when, and the kind of data as a fixed value. For each account and for a total: the day valued through with its reason as a fixed value, and the accounts a total leaves out. For attention items: a state for work that clears by itself. For the Ask box: why no model answers, as a fixed value, and when a used-up budget resets. For each account: how its data arrives and whether anything has arrived. For the fiefs pages: whether agents are on; and a model portfolio that is off answers *off*, not *not found*.
- **[P-122] Pages that are off say so.** The Fiefs view always shows for the owner and, while agents are off (D-212), says so with a link to the setting and to the agents guide. The model portfolio's page does the same while it is off. The Plugins page gives each plugin a status in words with its next step and, since installing stays in the CLI (D-46), prints the command wherever a page says a plugin is missing.
- **[P-123] Guidance is checked like docs.** Each feature people see has one journey, a kibi scenario for first use from a fresh install, listing what the page says for each precondition not met. A template check fails on an empty place that doesn't use the shared state block, a browser test follows the journey using only what the pages offer, and a manifest check asks a connector that feeds accounts for P-120's fields.

## Model portfolio and currency

- **[P-48] Each target's drawdown in its own currency.** A target's own max drawdown (D-54) is computed in the target's own currency, as drawdowns are usually quoted, so it can use the target's whole history. The model's drawdown is in the reporting currency (D-62), like its backtest.
- **[P-49] Cross rates through PLN.** When the reporting currency (D-62) isn't PLN, M0 converts with NBP table A cross rates: an amount in X becomes X→PLN divided by reporting-currency→PLN, on the same table. One FX source then serves any reporting currency until another FX plugin exists, and tax keeps using NBP directly (D-20). NBP's history starts on 2002-01-02 (R-17). Resolves T-12 if accepted.
- **[T-12]** Reporting currency vs exchange rates. D-62 makes the reporting currency a setting, but D-20 converts amounts with NBP table A, which quotes every currency only against PLN. A reporting currency other than PLN needs cross rates through PLN or another FX plugin. Proposed: P-49. Deferred past M0 (D-201).

