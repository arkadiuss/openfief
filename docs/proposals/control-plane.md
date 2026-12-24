# Proposals: control plane (fiefs and execution, M1 and M3)

Not decided. When the author decides an item, it moves into [DESIGN.md](../DESIGN.md) as a decision and leaves this file.

The control plane itself is decided in DESIGN.md's section 4 (D-232 to D-252). What remains here is the picture of how the pieces sit together and the points still open, most of them about the first live fief.

## Target architecture

How the M1 to M3 pieces would sit around the decided M0 core. Agent-side pieces are in [agents-and-models.md](agents-and-models.md).

```mermaid
flowchart TB
  owner(["Owner: web UI, phone"])

  subgraph host["OpenFief"]
    record["Core: transaction log,<br/>lots, valuations (M0)"]
    orch["Orchestrator<br/>schedules, events, agent lifecycle"]
    mcp["Agent tools<br/>Connect RPC"]
    reader["Reader<br/>untrusted text to typed notes"]
    router["Model router<br/>role to models to data tiers"]
    maint["Model-portfolio maintainer"]
    subgraph execpath["Execution path"]
      gw["Order gateway<br/>only holder of trading credentials"]
      pol["Pre-trade rules"]
      ledger["Budget ledger<br/>atomic reservations"]
      appr["Approvals"]
      kill["Kills,<br/>drawdown limit"]
      recon["Reconciler"]
    end
    audit[("Audit log")]
    jur["Jurisdiction pack: Poland"]
  end

  subgraph agentbox["Thesis agents: separate products, sandboxed"]
    agent["Agent plugin"]
  end

  subgraph modelbox["Model providers"]
    localm["Local models"]
    cloudm["Cloud frontier models"]
  end

  ibkr["IBKR accounts<br/>(broker wall, open)"]
  t212["Trading 212 (optional)"]
  news["News, filings, prices"]

  orch -- "wakes" --> agent
  agent -- "tools" --> mcp
  agent -. "model calls, core-routed" .-> router
  mcp -- "intents" --> gw
  mcp --> reader
  news --> reader
  gw --> pol
  gw --> ledger
  gw --> appr
  owner -- "approve with passkey" --> appr
  owner -- "kill" --> kill
  kill --> gw
  gw -- "orders" --> ibkr
  gw -.-> t212
  recon --> ibkr
  recon --> ledger
  ibkr --> record
  record --> jur
  jur -- "local limits" --> pol
  record --> maint
  maint --> router
  router --> localm
  router --> cloudm
  gw --> audit
  orch --> audit
```

## Broker wall

Every decided layer (D-240) runs on the OpenFief host. Only a limit at the broker survives a compromise of that host, and D-251 leaves its form to be chosen before M3.

- **[P-11] A linked cash account as the broker wall.** One IBKR linked cash account (no margin), with a username of its own, per offensive sleeve or per fief (R-35). The broker then bounds the losses to that account's cash, whatever happens on the host. Per sleeve, several fiefs share the bound (T-7).
- **[P-69] An AI Partition as the broker wall.** Where IBKR offers Autonomous Trading (R-36), OpenFief's gateway trades as the connected AI inside an AI Partition funded with exactly the fief's lease, with IBKR's guardrails set from the fief: the maximum order value, the hourly order limit and a net liquidation floor. Like a linked account, those limits hold even if the OpenFief host is compromised. It waits until a partition can be traded on paper, is reported apart from its account and is open to IB Ireland clients.

## Gateway and audit

- **[P-83] An anchor for the audit chain.** A hash chain kept only in the database shows a changed entry, but whoever can rewrite the table can rewrite the whole chain (D-250). So the chain's latest hash also leaves the database: the audit page shows it, the verify command prints it, and the core writes it to its log once a day. An owner who keeps any one of those can tell a rewritten chain from the real one. A stronger option for later: now and then the owner signs the latest hash with a passkey, and the signed hash is kept outside the database as well. The core can't make that signature, so a chain rewritten by whoever holds the server would lack it.

## Capital and venues

- **[P-21] Capital by track record.** Allocate capital the way multi-manager funds run "pods": paper trading first, then a small live lease, then scale up or cut.
- **[P-22] Execution venues.** IBKR is the primary execution venue; Trading 212 is optional (R-4). XTB, mBank and Revolut stay read-only, imported; a fief there runs in manual mode (D-235).

## Entities

- **[P-26] Control-plane entities.**

  | Entity | Key attributes |
  |---|---|
  | Fief | Lease amount and currency, used and available (D-236), state (D-239), mode (D-235), scope (D-240), gains setting and ceiling (D-237), drawdown limit (D-246), stage (paper or live), backing account |
  | Intent | Fief, instrument, side, quantity or notional, limit price, time in force, thesis version, invalidation conditions, source references |
  | Order | Broker order ID, account, limit price, quantity, state (D-249) |
  | Fill | Order, quantity, price, fees, time |
  | PolicyDecision | Allow, deny or needs approval; matched rule IDs; policy version; ledger reservation ID |
  | Approval | Intent, or a fief, lease or mode change; decision, passkey assertion, expiry |
  | AuditEvent | Sequence, time, actor, action, subject, payload hash, previous event hash |

## Security model

### Thesis agent: execution

- **Data seen:** the agent's own fief (lease, cash, holdings, working orders), its thesis, and public data as the reader's notes. Never the whole portfolio, never another fief.
- **Threats:** the agent, or text injected into it, tries to exceed its lease; concurrent intents race the budget; the agent obtains broker credentials; rapid-fire or manipulative orders; thinly traded instruments that are easy to move; spoofed approvals or approval fatigue; a compromised built-in UI that shows the owner one thing and has them sign another, since the device's passkey prompt names only the site; gateway bugs; the ledger drifting from the broker; compromise of the OpenFief host.
- **Controls:** D-240 to D-248. A broker wall (P-11, P-69) would bound the loss if the host is compromised. A compromised UI can't add a passkey of its own (D-183). What remains is one deceived tap: it can only get signed what the core asked to have signed, which includes an enrollment shown as something else. What was signed is kept with the approval (D-244) and every new passkey is announced, so a false approval or a planted key can be found afterwards but not prevented.

## Milestones

- **[P-28] M3 acceptance criteria: first small live fief.** Preconditions: OQ-3 answered; the broker wall chosen (D-251, OQ-20); the agent has passed M2 on paper for a period the author sets.
  1. One IBKR linked cash account without margin, funded only with the fief amount. The gateway is the only holder of trading credentials for it.
  2. Every live order goes through the gateway, and the fief starts in approve-each mode (D-235).
  3. A live kill drill with a working order: the order is cancelled and the fief suspended.
  4. Reconciliation is clean every day for the first 30 days, or every difference is explained in the audit log.
  5. The audit log is complete for every live order.
  6. Router and egress logs show no whole-portfolio data sent to a cloud model.
  7. Used only on the author's own account (see R-7).
- **[P-103] The demo's agents' account, its history and its live agent.** How the demo of D-263 is set up.
  - **The account.** The demo's offensive sleeve gains an account kept for agents (D-280) at a made-up practice broker. Its trading connection is the simulated broker, behind the same connection the gateway uses for any broker, and it is enabled only on a database that carries the demo's marker (D-68).
  - **The market.** The simulated broker prices the demo's made-up instruments from the dataset's seeded prices. A buy fills on the first trading day whose price is at or under its limit, and a sale on the first at or above it: whole, at that day's price, with a flat made-up fee. A day's price never changes once the demo has shown it, and each trading day adds one, so a live agent has a market to trade in.
  - **The history.** The seed run plays the scripted agent through the real gateway over the dataset's year, so the demo opens with a history: orders approved and filled, intents a rule denied, a fief suspended at its drawdown limit, a kill and its clearing, a direct trade, and an audit log whose chain verifies. Nothing in it is written around the gateway.
  - **Its approvals.** The history's approvals are real ones (D-244), signed during the seed run by a passkey made for that run. The run never stores the passkey's private key and removes the passkey before it ends: approvals already used stand and still verify (D-276), and nothing can sign with it again. No approval is taken without a signature, on a demo or anywhere.
  - **Live.** After the history the agent goes on waking on its schedule (D-260) on the demo host, its fief in autotrade, so a visitor always finds activity and nothing waits for the owner.
  - **What the agent can tell.** Nothing. An agent sends intents and gets fills back (D-234), and its contract says nothing about which broker is behind the gateway, so it acts on the simulated broker as it would on a paper or a live account. What keeps the demo from trading for real is on the gateway's side: the simulated broker is its only connection, the demo holds no broker credentials, and its instruments are listed nowhere.
  - **Trying it yourself.** A visitor only reads (D-68). The quickstart's local demo is the same setup with the reader as its owner, who can approve, deny and kill.

## Tensions

- **[T-7] Broker wall per sleeve vs GR-6 per agent.** If several fiefs share one linked account (P-11), the broker caps the sleeve, not each agent. An account or an AI Partition per fief (P-69) gives each agent its own bound. Depends on OQ-3 and OQ-20.

## Open questions

- **[OQ-3]** Can each IB Ireland linked account be a cash account with no margin, and is Autonomous Trading open to IB Ireland clients yet (R-35, R-36)?
- **[OQ-33]** How does a fief appear in the ledger: as a dimension of the ledger accounts inside an account (a sub-book), or as an account of its own, as a linked account per fief would make it (P-11)? M0's ledger holds no fiefs, so either is added without migrating what's stored.
- **[OQ-19]** Does live execution use the TWS API through IB Gateway, as paper trading does (D-251), with a person's login each week (R-34), or IBKR's AI connection inside an AI Partition (R-36)?
- **[OQ-20]** Broker-wall granularity and form: one linked account per offensive sleeve or per fief, or an AI Partition per fief? (T-7, P-11, P-69)
- **[OQ-37]** What does a read session, a viewer's or a demo visitor's, see of a fief? Read access (D-137) names no fief, intent, order or policy decision, and a thesis is the owner's alone (D-229), so the demo's agent (D-263) shows a visitor nothing until this is settled. One answer: a fief's lease, usage, orders, fills and policy decisions follow its account's grant (D-209), and its thesis and reviews (P-101) are a grant of their own, which the demo gives its visitors.
