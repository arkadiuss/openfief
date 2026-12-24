# Proposals: agents and models (M2)

Not decided. When the author decides an item, it moves into [DESIGN.md](../DESIGN.md) as a decision and leaves this file.

This area covers running agents (GR-5, GR-7, GR-9, GR-10), the model-portfolio maintainer (GR-4) and model choice per role (GR-8, GR-11). The execution path the agents feed is in [control-plane.md](control-plane.md).

## Agents

Decided in DESIGN.md's section 4.4: the agent as a sandboxed plugin over Connect RPC (D-253), its two model modes (D-254), the eval it must pass (D-256), the two agents of M2 (D-257), the reader and its watchlist (D-258, D-259), wakes (D-260), the review an agent writes and the owner's feedback on it (D-298, D-299), and the demo's agent (D-263, D-300).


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
  | Inbound | Wake with an event (D-260) and a context: thesis, own-fief snapshot, the reader's notes (D-258), its last review and the owner's feedback (D-298, D-299), recent decisions. Never T0. |
  | Tools | Read fief state. Read market data. Read the reader's notes and ask for an instrument or topic to be watched (D-259). Register or clear price triggers. Submit or cancel an intent, or in draft-only mode write up a draft (D-235). Propose a thesis update. Request a lease change (always needs approval). Write to and read its own memory (P-72). Register a one-off wake (P-73). Call models through the core, for a core-routed agent. |
  | Outbound | Intents (instrument, side, size, limit price, time in force, thesis reference, invalidation conditions, source references), research notes, and a review at the end of each wake (D-298). |

- **[P-72] An agent's memory lives in the core.** An agent's pod keeps nothing that has to survive a restart. Beside its reviews (D-298), the core stores, per fief, what else the agent writes down: its research with sources, its forecasts and how they scored, and a checkpoint of unfinished work. It is T1 data of that thesis, the owner reads it on the fief's page, and the next instance or version of the agent starts from it.
- **[P-109] A fief wakes its agent when it becomes active.** D-260 wakes an agent on its schedule and on events, and names no wake for the moment a fief becomes active. So today a newly approved fief first wakes at the next close, and a fief re-approved after a suspension does too. Proposed: becoming active wakes the agent once, at once and outside the day's cap on event wakes, as the owner's feedback does (D-299). The owner has just signed, and the agent's first review (D-298) says what it intends before it sends any order.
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
