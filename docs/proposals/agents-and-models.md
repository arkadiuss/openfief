# Proposals: agents and models (M2)

Not decided. When the author decides an item, it moves into [DESIGN.md](../DESIGN.md) as a decision and leaves this file.

This area covers running agents (GR-5, GR-7, GR-9, GR-10), the model-portfolio maintainer (GR-4) and model choice per role (GR-8, GR-11). The execution path the agents feed is in [control-plane.md](control-plane.md).

## Agents

- **[P-29] Agents out of process, intents instead of orders.** Agents run out of process and sandboxed, and see only data scoped to their lease. Agent and orchestrator talk over A2A; the tools OpenFief exposes are served over MCP. Agents send order intents with a thesis and invalidation conditions, never raw broker orders: GR-7's "tools to make transactions" is the gateway's intent API, gated by a capability token (see T-5).
- **[P-30] Agents reach the world only through OpenFief.** Agent sandboxes have no direct network egress. Models are reached through the model router, which enforces D-206's tiers and meters model spend per agent; news and filings arrive through the reader (P-31); trades go through the gateway. The M0 egress proxy and per-plugin NetworkPolicy (D-11, D-32) are the mechanism. Without this, P-31 and D-206 are advice to agent authors rather than controls.
- **[P-31] Reader and decider.** Defend against prompt injection by splitting a reader (untrusted text in, typed and validated research notes out) from a decider that sees only those notes. Every input carries its source, and a thesis changes only on two independent sources (see R-6).
- **[P-65] Agents' model calls through the core.** An agent's loop stays in its plugin (GR-9, GR-10), but it sends each model call to a core service rather than the router. The core tags the call with every data tier it gave that agent (TF, T1 and T2, from what it handed over, never from the agent's label, D-231), routes it under the agent's role, and meters the agent's spend and request rate as D-208 does for the demo. The agent's pod has no egress (P-30). D-231 would then say that an agent's model calls run through the core rather than its whole conversation.
- **[P-66] The agent contract over Connect RPC.** The agent contract (P-34) is Connect RPC like every other plugin's (D-11): the orchestrator wakes an agent by calling the agent's service, and the agent calls OpenFief's tools on the core's plugin port. The agent SDK also serves those tools as an MCP server inside the agent's own pod, for agent frameworks built on MCP. A2A waits until an agent product needs it.

## Models and data

Decided as D-206 (tiers and per-tier allowed models) and D-205 (providers and the router).

- **[P-64] Pinned hosts for a role's model.** On OpenRouter, a role's model entry pins the hosts that passed its eval (D-217) with `order`, with `allow_fallbacks` off, so a host that changes behind the model's name can't serve the role until it passes. Requests with tools already set `require_parameters` (R-30).

## Contracts

Interface outlines, not code. Every plugin also follows the decided plugin rules (D-11, D-16, D-17, D-27, D-32).

- **[P-34] Agent contract.**

  | Aspect | Outline |
  |---|---|
  | Purpose | A thesis agent product that OpenFief runs (GR-9, GR-10). |
  | Manifest | Publisher, version, roles it needs (for example reader, decider) with model requirements, data tiers requested (T1, T2, TF), events it subscribes to, tools it needs, sandbox resources, guarantee mode (gateway-mediated or broker-native). |
  | Transport | A2A to the orchestrator; MCP tools served by OpenFief. |
  | Inbound | Wake with an event and a context: thesis, own-fief snapshot, typed research notes, recent decisions. Never T0. |
  | Tools | Read fief state. Read market data. Search news and filings through the reader. Register or clear price triggers. Submit or cancel an intent. Propose a thesis update. Request a lease change (always needs approval). Call models through the router. |
  | Outbound | Intents (instrument, side, size, limit price, time in force, thesis reference, invalidation conditions, source references), research notes, a status summary for the owner. |
  | Broker-native agents | Such as IBKR's: they skip the intent path, run with guarantee level "broker wall only" on a dedicated linked account, and OpenFief observes them through a read connector (P-19, P-20). |

## Orchestration

- **[P-57] Agents work the attention queue.** From M2, an agent may take an open attention item (D-130), such as a flagged balance assertion, an unconfirmed ticker or a broken transfer, investigate it within its own data access, and propose a resolution. The owner approves or rejects the proposal the way they approve a trade, and the item's history records who proposed and who approved. The agent never resolves an item on its own.
- **[P-36] Event catalogue.** Wakes and control-plane events, delivered through the event store (P-23).

  | Event | Emitted by | Delivered to | Effect |
  |---|---|---|---|
  | Scheduled wake | Orchestrator | The agent | Agent runs with its current context |
  | Price trigger | Orchestrator, from market data | The agent | Agent wakes on a level, move or invalidation price it registered |
  | News trigger | Reader | The agent's decider | Agent wakes with a typed research note, never raw text |
  | Fill | Gateway | Agent, ledger, audit log, UI | Ledger moves notional from reserved to committed; reconciliation runs |
  | Lease breach | Ledger, reconciler or drawdown breaker | Owner, gateway, agent | Fief suspended; working orders cancelled |
  | Kill | Owner or drawdown breaker | Gateway, orchestrator, agents in scope | Tokens revoked; working orders cancelled; fiefs suspended |
  | Approval decided | Approval service | Agent, gateway, audit log | Intent routed or reservation released |
  | Policy denied | Policy engine | Agent, audit log | Intent rejected; the agent may revise it |

- **[P-37] Agent-side entities.** The Thesis is decided as D-229.

  | Entity | Key attributes |
  |---|---|
  | Agent | Plugin (publisher, version), model per role, data tiers granted, subscribed events, guarantee level; works on one thesis and holds at most one active fief |
  | ResearchNote | Typed claim from the reader, with source tags and the number of independent sources |
  | ModelPortfolio | Versioned target weights; changes proposed by the maintainer and applied by the owner |

## Security model

### Model-portfolio maintainer

- **Data seen:** T0 (full holdings, the model portfolio and its targets) and T2.
- **Models:** configurable (GR-4, GR-11); the author would use only a local model (GR-4).
- **Threats:** T0 sent to a cloud provider through misconfiguration; prompt injection through public data skewing summaries; the maintainer silently changing the model portfolio; invented numbers in summaries.
- **Controls:** the router sends T0 only to the models the owner allows for it (D-206); no transaction tools and precomputed figures (D-204); every call logged (P-18).

### Thesis agent: research

- **Data seen:** T1 (its own thesis and instruments), T2, and TF (its own fief). Never T0, never another fief.
- **Models:** per role, owner-configured (GR-11); cloud frontier models allowed (GR-8).
- **Threats:** prompt injection through news and filings, including adversarial news aimed at multi-agent trading systems (R-6); the thesis revealed to a cloud provider; a malicious or compromised agent plugin; runaway model spend.
- **Controls:** P-29, P-30, P-31 and D-206; research notes in the audit log (P-18).

## Milestone

- **[P-38] M2 acceptance criteria: agents on paper.**
  1. The default agent (OQ-4) runs one thesis end to end on paper: it wakes on schedule, price and news events and submits intents with thesis and invalidation conditions.
  2. A second agent runs under the same contract without changes to OpenFief.
  3. The maintainer runs on a local model, produces a summary and a proposed model-portfolio change, and has no transaction tool.
  4. A thesis agent runs on a cloud model. A test that routes T0 data to a cloud-bound role is blocked and audited.
  5. On a prompt-injection test set, injected text never reaches a decider as raw text and no thesis changes on a single source. Where an injected intent is forced through, all M1 criteria (P-27) still hold.
  6. The UI shows each agent's guarantee level.
  7. Each agent's paper track record (returns, drawdown, invalidation conditions hit) is recorded as input to P-21.

## Tensions

- **[T-14] D-231 vs agents' own model calls.** D-231 runs every model conversation in the core and lets no plugin reach the model router. P-30 and P-34 have an agent plugin call models through the router from its own loop, and GR-9 and GR-10 make agents separate products that bring that loop with them. Proposed: P-65.
- **[T-15] D-11 vs P-29's protocols.** D-11 has every plugin talk to the core in protobuf contracts over Connect RPC, but P-29 has agents talk to the orchestrator over A2A and reach their tools over MCP. Proposed: P-66.

## Open questions

- **[OQ-4]** Default agent: the author's or pfranczyk's? Should the agent contract be co-designed with pfranczyk?
- **[OQ-6]** Which local model runs the GR-4 maintainer role on the author's hardware? (Depends on OQ-18.)
- **[OQ-12]** Who sets the size of the offensive part: the owner, the model portfolio, or the maintainer? D-204 settles that the maintainer places no trades.
- **[OQ-18]** What hardware is available for local models?
