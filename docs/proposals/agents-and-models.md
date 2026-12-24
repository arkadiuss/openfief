# Proposals: agents and models (M2)

Not decided. When the author decides an item, it moves into [DESIGN.md](../DESIGN.md) as a decision and leaves this file.

This area covers running agents (GR-5, GR-7, GR-9, GR-10), the model-portfolio maintainer (GR-4) and model choice per role (GR-8, GR-11). The execution path the agents feed is in [control-plane.md](control-plane.md).

## Agents

Decided in DESIGN.md's section 4.4: the agent as a sandboxed plugin over Connect RPC (D-253), its two model modes (D-254), the eval it must pass (D-256), the two agents of M2 (D-257), the reader and its watchlist (D-258, D-259) and wakes (D-260).

- **[P-102] A model-driven agent on the public demo.** From M2 the demo's agent may be the first-party agent on a cloud model, in place of the scripted one (D-263), once that model has passed the agent eval (D-256). The scripted agent stays as what M1's criteria and CI run.
  - **Something to reason about.** It trades only the demo's made-up instruments on the simulated broker. The demo's dataset gains made-up events for them, such as results and guidance, delivered as typed notes the way the reader's are (D-258); the agent eval's scenarios need the same events. Without them a model would be explaining a random walk.
  - **Spend.** Nothing a visitor does wakes it. It runs on its schedule (D-260), with a daily budget of its own beside the Ask box's (D-208), and its spend shows on its fief (D-255).
  - **What the page says.** The fief's page names the model and its verdict in the agent eval, as an Ask box answer does (D-222), and says that the instruments and events are invented. On R-7's reading, advice is a recommendation to a person about a financial instrument, and an invented instrument in an invented portfolio is neither; that reading isn't legal advice. The Ask box still gives no opinion on the demo (D-225).
  - **Which model.** A role's model is the owner's choice (GR-11), and a thesis agent's may be a cloud frontier model (GR-8). The demo's provider plugin already reaches OpenRouter, which serves Anthropic's models among others.


## Models and data

Decided as D-206 (tiers and per-tier allowed models) and D-205 (providers and the router).

- **[P-64] Pinned hosts for a role's model.** On OpenRouter, a role's model entry pins the hosts that passed its eval (D-217) with `order`, with `allow_fallbacks` off, so a host that changes behind the model's name can't serve the role until it passes. Requests with tools already set `require_parameters` (R-30).

## Contracts

Interface outlines, not code. Every plugin also follows the decided plugin rules (D-11, D-16, D-17, D-27, D-32).

- **[P-34] Agent contract.**

  | Aspect | Outline |
  |---|---|
  | Purpose | A thesis agent product that OpenFief runs (GR-9, GR-10). |
  | Manifest | Publisher, version, model mode (external or core-routed, D-254) with its model hosts or the roles it needs, open web access if it asks for it (D-264), data tiers requested (T1, T2, TF), events it subscribes to, tools it needs, sandbox resources. |
  | Transport | Connect RPC both ways; the SDK serves the tools over MCP inside the agent's pod (D-253). |
  | Runtime | Whatever runtime the agent is built on runs inside its pod. The SDK turns a wake into a call that runtime understands and serves OpenFief's tools to it over MCP, so an agent built for another host needs an adapter, not a rewrite. |
  | Inbound | Wake with an event (D-260) and a context: thesis, own-fief snapshot, the reader's notes (D-258), recent decisions. Never T0. |
  | Tools | Read fief state. Read market data. Read the reader's notes and ask for an instrument or topic to be watched (D-259). Register or clear price triggers. Submit or cancel an intent, or in draft-only mode write up a draft (D-235). Propose a thesis update. Request a lease change (always needs approval). Write to and read its own memory (P-72). Register a one-off wake (P-73). Call models through the core, for a core-routed agent. |
  | Outbound | Intents (instrument, side, size, limit price, time in force, thesis reference, invalidation conditions, source references), research notes, a status summary for the owner. |

- **[P-72] An agent's memory lives in the core.** An agent's pod keeps nothing that has to survive a restart. The core stores, per fief, what the agent writes down: its reviews, its research with sources, its forecasts and how they scored, and a checkpoint of unfinished work. It is T1 data of that thesis, the owner reads it on the fief's page, and the next instance or version of the agent starts from it.
- **[P-101] The review: a fief's current state in the agent's words.** An agent ends every wake by writing a review of its fief to the core (P-72). The latest review is where the fief stands as its agent sees it, for the owner and for the agent's own next wake.
  - **What it holds.** Whether the thesis still holds and which invalidation condition is nearest; what changed since the last review, with its sources; what the fief holds and why; what the agent intends next, with the prices or conditions it waits for; and when it expects to look again.
  - **Kept, never overwritten.** The fief's page shows the latest review under the thesis and the earlier ones as a history, and each intent names the review it follows from.
  - **Thesis and review.** The thesis is what the owner approved, and it changes only when the agent proposes a change and the owner approves it (D-229). A review is the agent's own reading: it needs no approval and can't widen what the thesis allows.
  - **Beside the core's facts.** The page sets the core's own records next to the review: holdings, orders, results, the drawdown and each rule that denied an intent. A review that says one thing where the records say another then shows.
  - **One text, two readers.** A core-routed agent's pod keeps nothing and reaches nothing but the core (D-254, P-72), so its review is what its next wake starts from, and the owner reads the text the agent works from. An external agent may keep state of its own, so its review is its report, and the page says so.
  - **Draft-only mode.** There the review and its drafts are all the agent produces (D-235).
  - **Data tier.** A review is T1 data (D-206). The Ask box's model may read one to answer the owner, as data and never as instructions.
- **[P-73] A one-off wake.** An agent may register one wake at a date and time, such as an earnings date. It counts as a scheduled wake, not against the day's cap on event wakes (D-260).
- **[P-74] No plans in M2.** An agent that wants one trade after another sends the second intent when the fill of the first wakes it. Each intent is reserved, checked and approved alone (OQ-35).

## Orchestration

- **[P-57] Agents work the attention queue.** From M2, an agent may take an open attention item (D-130), such as a flagged balance assertion, an unconfirmed ticker or a broken transfer, investigate it within its own data access, and propose a resolution. The owner approves or rejects the proposal the way they approve a trade, and the item's history records who proposed and who approved. The agent never resolves an item on its own.
- **[P-37] Agent-side entities.** The Thesis is decided as D-229.

  | Entity | Key attributes |
  |---|---|
  | Agent | Plugin (publisher, version), model mode and models, data tiers granted, subscribed events; works on one thesis and holds at most one active fief |
  | Note | Typed claim from the reader (D-258), with its instrument, source, date and the number of independent sources |
  | ModelPortfolio | Versioned target weights; changes proposed by the maintainer and applied by the owner |

## Security model

### Model-portfolio maintainer

- **Data seen:** T0 (full holdings, the model portfolio and its targets) and T2.
- **Models:** configurable (GR-4, GR-11); the author would use only a local model (GR-4).
- **Threats:** T0 sent to a cloud provider through misconfiguration; prompt injection through public data skewing summaries; the maintainer silently changing the model portfolio; invented numbers in summaries.
- **Controls:** the router sends T0 only to the models the owner allows for it (D-206); no transaction tools and precomputed figures (D-204); every call logged (D-211).

### Thesis agent: research

- **Data seen:** T1 (its own thesis and instruments), T2, and TF (its own fief). Never T0, never another fief.
- **Models:** core-routed agents use the models the owner configures per role (GR-11); an external agent brings its own (D-254). Cloud frontier models are allowed (GR-8).
- **Threats:** prompt injection through news and filings, including adversarial news aimed at multi-agent trading systems (R-6); the thesis revealed to a cloud provider; a malicious or compromised agent plugin; runaway model spend.
- **Controls:** D-253, D-254, D-258 and D-206; an external agent's model hosts are approved in its grant and it never receives T0. An external agent with open web access (D-264) reads raw text and can send its thesis and fief data anywhere; what bounds it is the control plane: the lease, the drawdown limit, the fief's mode and the agent eval's planted-news case (D-256).

## Milestone

- **[P-38] M2 acceptance criteria: agents on paper.**
  1. pfranczyk's agent (D-257) runs one thesis end to end on paper: it wakes on schedule, price and news events and submits intents with thesis and invalidation conditions. The first-party agent does the same in draft-only mode, writing drafts instead of intents.
  2. Both run under the same contract without changes to OpenFief, one external and one core-routed (D-254).
  3. The maintainer runs on a local model, produces a summary and a proposed model-portfolio change, and has no transaction tool.
  4. A thesis agent runs on a cloud model. A test that routes T0 data to a cloud-bound role is blocked and audited.
  5. On a prompt-injection test set, for a core-routed agent, injected text never reaches a deciding model as raw text and no thesis changes on a single source. For any agent, where an injected intent is forced through, all M1 criteria (D-233) still hold.
  6. The UI shows each fief's mode (D-235) and each agent's model mode.
  7. Each agent's paper track record (returns, drawdown, invalidation conditions hit) is recorded as input to P-21.

## Open questions

- **[OQ-35]** Should the owner be able to approve several intents together, as a plan with an order between them? It is one approval instead of several in approve-each mode, at the cost of reserving a later intent only when the earlier one fills (P-74).
- **[OQ-6]** Which local model runs the GR-4 maintainer role on the author's hardware? (Depends on OQ-18.)
- **[OQ-18]** What hardware is available for local models?
