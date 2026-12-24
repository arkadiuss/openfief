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
- **[P-88] An account kept for agents.** A trading connection (D-269) is made only to an account kept for agents. Such an account holds its fiefs' cash and holdings, the unleased cash of its sleeve and what revoked fiefs passed to the owner (D-239); the owner invests for themselves in other accounts, and when the connection is first made the account holds cash only. At IBKR it is a linked account, opened under the same login with free transfers to and from the main one (R-35), and a paper account already is one. It is also the account a broker wall needs (P-11), so nothing is set up twice. The gateway then compares the account with the ledger exactly, not only for a shortage, so a buy placed directly at the broker shows as well as a sale (P-89). With a username of its own, the gateway's credentials reach nothing else the owner holds.
- **[P-70] Matching a hand-placed order.** In manual mode (D-235) the intent keeps its reservation while it waits. The owner marks it placed, and the imported transaction that matches its instrument, side and quantity within a few days becomes its fill, at the price and fee the import reports. A transaction that matches no waiting intent is the owner's own trade, booked outside any fief; it suspends a fief only by leaving it short (P-89). The owner can cancel a waiting intent, which releases its reservation.

## Gateway and audit

- **[P-83] An anchor for the audit chain.** A hash chain kept only in the database shows a changed entry, but whoever can rewrite the table can rewrite the whole chain (D-250). So the chain's latest hash also leaves the database: the audit page shows it, the verify command prints it, and the core writes it to its log once a day. An owner who keeps any one of those can tell a rewritten chain from the real one. A stronger option for later: now and then the owner signs the latest hash with a passkey, and the signed hash is kept outside the database as well. The core can't make that signature, so a chain rewritten by whoever holds the server would lack it.
- **[P-87] A kill spares the owner's sale.** A kill cancels the orders that agents' intents became. It leaves the open orders of the owner's own sale (D-271) working: the owner confirmed them separately, and cancelling them would put back the risk the owner chose to shed. The kill dialog lists those orders, and the owner cancels a sale as an action of its own, in an owner session with no passkey. D-233's fifth criterion would then cover every working order of an agent's intent.
- **[P-89] A trade placed directly at the broker.** Every order the gateway sends carries OpenFief's reference. An order or a fill on the account without it is a direct trade: the owner's or an intruder's, and never an agent's, which has no route to the broker (D-234). The comparison of orders decides first: a difference in one of the gateway's own orders, such as a fill that is missing or over-reported (D-279), a status or a quantity that doesn't match, or an order the broker lists twice, belongs to that order's fief and suspends it, also when the account shows a surplus. A buy of the gateway's whose fill hasn't arrived looks like a surplus too, so cash or units count as a direct trade's only once no order carrying the reference explains them. A direct trade is booked on the account outside any fief, as a fill for a closed fief is (D-247), and raises an attention item at once. It suspends every fief it leaves short. A fief is short of cash when the account's cash in a currency no longer covers what its fiefs still have to spend in it, and short of holdings when the account holds fewer units of an instrument than its fiefs do. A shortage can't be traced to one fief, so it suspends every fief on the account with unspent cash in that currency, or every fief holding that instrument; that is the affected fief of D-247. A direct trade that leaves every fief whole suspends none, and the owner selling what a revoked fief passed to them is the ordinary case. A surplus that neither an order of the gateway's nor a direct trade explains likewise raises an attention item and suspends nothing. D-233's sixth criterion would then read: a trade placed directly in the broker account is caught, raises an attention item, and suspends every fief it leaves short.
- **[P-90] A fief's account.** A fief names one account, which belongs to an offensive sleeve and decides the fief's modes (D-269). The account is chosen when the fief is proposed, is part of what the owner's approval signs (D-244), and never changes: a thesis moves to another account by closing its fief and proposing a new one. The lease is backed by cash in that account, not only in its sleeve (D-238): when a fief or a lease change is approved, what the account's fiefs still have to spend in the lease's currency, the new amount included, can't exceed the account's cash in that currency.
- **[P-91] The gateway's time limits.** Two of the gateway's durations are promises to the owner and belong in the design, each with a default the owner can change in settings. Reconciliation is stale (D-248) once the last completed comparison of a fief's account is more than 15 minutes old. An unexplained difference suspends (D-247) once it has lasted 10 minutes: IBKR's API refreshes an account's values every three minutes unless a position changes (R-38), so that spans about three refreshes. Neither default has been measured, and both are checked on a paper account before any live fief. The others are settings of the install with defaults, described in the reference documentation and not in the design: the timeout of a call to the broker, the wait before an unanswered order is looked up, how often the scheduled comparison runs, and how long a fill still in flight is allowed for. The settings refuse a schedule slower than the staleness limit.
- **[P-92] Failing closed also stops sending.** While the budget ledger, the audit log or the reconciliation state is unavailable or stale (D-248), the gateway sends no new order to the broker, as well as taking no new intent. An order already routed and not yet sent is held as it is. When the gateway recovers the order is sent, unless its intent has expired or a kill stands, which end it as they would any routed order (D-249). The owner's own sale (D-271) and every cancellation are sent whenever the ledger and the audit log can record them: stale reconciliation and missing rules don't hold them back, since they only take risk off.
- **[P-93] Withdrawing an intent.** The agent that sent an intent can withdraw it at any point before it is filled, not only once the broker has accepted the order. A reserved or waiting intent is released. A routed order is cancelled as soon as the broker has it, and released if the broker never took it. A working order is cancelled as D-249 has it. Where the agent withdraws while a call to the broker is still unanswered, nothing is released until the lookup shows the broker never took the order, and the reservation stays held until then. D-249's diagram would then name the agent on its edges out of reserved, waiting and routed.
- **[P-94] The owner cancels a single order.** The owner can withdraw any single intent or cancel any single order of a fief, as its agent can (P-93), without a kill and without suspending the fief. Today the owner can only deny an intent that waits for them, or kill the fief. It needs an owner session and no passkey, and M1 doesn't depend on it.
- **[P-95] A fee in another currency.** A broker may charge a fill's fee in a currency other than the lease's, such as the account's base currency. The fee still counts against the lease (D-236); otherwise an agent's trading costs would fall outside it. It is converted once, at the latest rate the ledger holds when the fill is booked (D-20), and never again. The ledger books two movements, so each currency's cash still matches the broker's: the fief pays the converted amount, in its own currency, to the account's cash outside the fief, and that cash pays the broker's fee in the currency charged. A reservation estimates such a fee the same way (D-241). Where the ledger has no rate for the pair, the fill is booked with its fee not yet counted, and the fief is suspended until a rate arrives. IBKR quotes its commission for Warsaw shares in PLN (R-39), so the case is expected at other brokers and venues.
- **[P-96] A rebate.** A broker may pay a rebate on a fill, which is a fee below zero. In the lease's currency it counts as proceeds of that fill: it fills the fief's shortfall first, and is otherwise swept or compounded as any gain is (D-237), so it never gives a fief more to spend than its lease. In another currency it stays on the account outside the fief and gives the fief nothing back, since crediting the fief would promise it cash in its own currency that the account may not hold.
- **[P-97] A corrected execution.** A broker may correct an execution after reporting it, or cancel it. A connector gives each execution an ID that stays the same across corrections, with a revision beside it; at IBKR the revision is the digits after the ID's final period (R-39). A fill is keyed by that ID, wherever it arrives from, so a correction is a new version of the same fill: it supersedes the earlier one, which is kept (D-18), and a version already booked changes nothing when it is repeated. A correction is the broker's fact and is always booked (D-247). The budget ledger books the difference when the correction arrives and reworks nothing in between: on units the fief still holds, as a change to their number or cost; on units already sold, as a loss or as proceeds; and the fee's change likewise. A cancelled execution is a correction to nothing. Every correction raises an attention item. It suspends the fief only where the corrected fill does what no fill may: takes the fief past its lease, is priced past its order's limit, or leaves the fief having sold more than it holds. A correction for a fief that is closed or handed over is booked on the account outside any fief.
- **[P-98] An order the broker can't account for.** A call that places an order may go unanswered, and a broker remembers finished orders only for a time. Its trading connector declares that time as a fact of the connection, and it is no setting: through IB Gateway, IBKR's API reports executions since midnight only (R-40). If the gateway can't ask about the order within that time, and the broker's open orders don't show it, nobody can say whether the order was never taken or was taken, finished and forgotten. The gateway never places it again. It keeps the reservation, marks the order unaccounted for and suspends the fief. The owner settles it as D-279 has it, at what has been booked, which is nothing, so the reservation is released. What the owner states is, for each order, that it didn't fill, which the broker's own history shows them; they aren't asked for holdings. Unaccounted orders for the same instrument on one account are settled together in one step, since a buy and a sale could each hide the other's fill. Settling is refused while any of them may still be open, and unless, with all of them taken as unfilled, the account's units of that instrument and its cash in that currency match the ledger (P-88); the screen shows both. Where one of them did fill, no statement of the owner's books it and no fill is entered by hand: the fill comes with the account's import under the broker's execution ID (D-279), matched to its order as P-70 matches a hand-placed order, and by the order's reference where the statement carries one, which IBKR's does only in a single-day query (R-40); the others are settled after it. It needs an owner session and no passkey: the fief stays suspended, and the money can be spent again only after the owner's re-approval (D-239), which is signed and names the order settled this way. A fill that turns up afterwards is still booked (D-279). In D-249's diagram the order stays routed until it is settled, and the edge from routed to released would gain this cause.
- **[P-99] The broker's list ends an order whose last event was lost.** The broker's own list of orders is as much its confirmation as the event the gateway waits for. Where that list has shown an order finished for longer than the allowance for an event in flight (P-91), the gateway ends the order from the list, at the filled quantity the list gives. Fills the list counts and the gateway never received one by one stay reserved and suspend the fief, as D-279 has it.
- **[P-100] The owner resolves a kept fill.** A fill the ledger can't book is kept, and its fief is suspended: a fill with no time, one whose execution ID another order already has, or one that names an order or an account that isn't the fief's. While a fill is kept the fief can't be re-approved, handed over or closed, and its orders can't be settled, and for some of these nothing the broker sends later changes that. So the owner has one audited action for a kept fill, with two answers. "It isn't this fief's" ends the keeping: the fill stays as a record with the owner's answer. Where it can be booked as it stands, it is booked on the account it names, outside any fief, as D-247 does for a closed fief. Where it can't, because it has no time or its execution ID is already booked, nothing is booked and no ID is made up for it: an ID of the ledger's own would not match the account's import, which brings the transaction under the broker's ID if there was one (D-18), and until then reconciliation shows any difference (P-89). A fill whose execution ID is already booked can only get this answer. "Book it like this" books it in the fief with what the owner supplies: which of the fief's orders it belongs to, an order for the same instrument and side; its time, where the broker gave none; and its fee, where the broker gave none. The owner never changes the instrument, the side, the quantity, the price or the execution ID, which are the broker's facts, and what the broker later reports for the same execution corrects the owner's entry (P-97). Either answer needs an owner session and no passkey, for the reason P-98 gives: the fief stays suspended until the owner's re-approval, which is signed and lists the fills resolved by hand. M1 needs the first answer, so that no fief is left without an end; the second can wait for the first real broker, whose fills will show which corrections are needed.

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

## Tensions

- **[T-7] Broker wall per sleeve vs GR-6 per agent.** If several fiefs share one linked account (P-11), the broker caps the sleeve, not each agent. An account or an AI Partition per fief (P-69) gives each agent its own bound. Depends on OQ-3 and OQ-20.

## Open questions

- **[OQ-3]** Can each IB Ireland linked account be a cash account with no margin, and is Autonomous Trading open to IB Ireland clients yet (R-35, R-36)?
- **[OQ-33]** How does a fief appear in the ledger: as a dimension of the ledger accounts inside an account (a sub-book), or as an account of its own, as a linked account per fief would make it (P-11)? M0's ledger holds no fiefs, so either is added without migrating what's stored.
- **[OQ-19]** Does live execution use the TWS API through IB Gateway, as paper trading does (D-251), with a person's login each week (R-34), or IBKR's AI connection inside an AI Partition (R-36)?
- **[OQ-20]** Broker-wall granularity and form: one linked account per offensive sleeve or per fief, or an AI Partition per fief? (T-7, P-11, P-69)
