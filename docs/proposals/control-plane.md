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
- **[P-105] A fief's scope limits what it buys.** The scope's instrument list and its maximum notional (D-240) are read as limits on what an agent may acquire: the maximum is per order, and both apply to a buy. While the fief is active, its agent can always sell what the fief holds: in one order, since each holding keeps the fee of one complete exit reserved for that (D-241), and also after the owner took the instrument off the list, until the fief holds none. Limit orders only, the price band, the rate limit and minimum liquidity apply to a sale as to a buy (D-242). The sides stay the owner's choice, and the form says that a fief set to buy only leaves every sale to the owner. As the rules are built today, both limits stop a sale too: a holding larger than the maximum is sold in parts, and one whose instrument was removed can't be sold by the agent at all.
- **[P-106] A fief whose scope expires is suspended.** D-240 gives the scope an expiry and D-239 has no transition for it, so today an expired fief stays active with every intent rejected and its orders still at the broker. Proposed: expiry is one more cause of suspension (D-239), and nothing new. Intents are refused, working orders are cancelled, holdings are kept and nothing sells by itself, as at a drawdown limit (D-246); the owner re-approves the fief with a new expiry in one approval (D-270), or sells, or closes it. An attention item (D-130) says seven days ahead that the expiry is coming, and a later expiry is a looser setting that needs an approval (D-265). The other answer keeps the agent selling after expiry and cancels only its open buys; it adds a state between active and suspended, and it leaves an agent the owner hasn't looked at for a whole term trading on.
- **[P-107] A kill ends the unsigned requests in its scope.** D-275 voids every approval in a kill's scope not yet acted on, and releases an intent that waits for the owner. It doesn't name the requests the owner hasn't signed yet for a new fief, a lease change, a mode change, a looser setting or a move to a newer thesis version (D-276, D-301), which today outlive the kill and can be signed once it is cleared. Proposed: a kill ends those too, and whoever wanted the change asks again after the kill is cleared, when the owner decides knowing why they killed.
- **[P-112] Taking the approvals back reaches a fief approved and not yet active.** When the owner signs out every session (D-183), the page lets them take the approvals back as well, which ends every open request and voids every approval nothing has used yet, whichever passkey signed it. No decision records that choice yet. A fief that is approved and not yet active is left out of it today and stays approved, so an owner who suspects a thief and signs out everywhere, without yet removing the passkey, leaves a fief the thief had approved free to become active. A kill and the removal of the passkey that signed it both send such a fief back to proposed (D-239, D-275). Proposed: taking the approvals back does too, and what already took effect stands. The other answer leaves it, and the page says that such a fief stays approved until its passkey is removed.
- **[P-108] Values the new-fief form suggests.** As with the drawdown limit (D-246), the form suggests a value for each rule parameter and applies none by itself: a price band of 5%, 10 intents an hour, a maximum of 20% of the lease per order and an expiry 90 days ahead. It suggests no minimum turnover, which the owner states or leaves at zero (D-273).
- **[P-110] The gateway reads a fief's rules and mode again when it sends an order.** An order can be routed and not yet sent: for a moment always, and for minutes while the gateway holds it (D-287) or the broker can't be reached. Today such an order keeps what it was let through with, so a buy of 100 leaves after the owner tightened the fief's maximum to 50, and an order leaves unapproved after the owner lowered autotrade to approve-each (D-268). Proposed: the line is the broker and not the gateway's own step. Before an order's first attempt the gateway checks the fief's scope, rules and mode as they are then. An order the rules now deny is withdrawn and its reservation released; one whose mode now asks for the owner waits for an approval, or is released under draft-only, as an intent not yet routed is (D-268). An order already at the broker stays, since the owner may want it and a cancellation can cross a fill: the page that tightens says how many are open, and a kill stops them (D-245). This adds a cause to D-287 and moves D-268's line from routed to sent.
- **[P-111] The market-data connector also prices what fiefs may trade.** A fief's rules and its drawdown limit need closes and volumes for the instruments on its list (D-242, D-246), some of which nobody holds yet. A sync carries only what the owner holds and the model portfolio's targets (D-93), and the install tells the owner that the plugin learns what they hold (D-123). So an instrument a fief names and nobody holds has no price, and every intent for it is denied.
  - **What joins the list.** The instruments on a fief's list (D-240), from the moment a request to approve the fief is open until the fief is closed or revoked, or the request is denied or expires. Never a thesis's text, and not the instruments of a thesis no request names. Where a connector's quota runs short, holdings and model targets come first.
  - **What the provider learns.** What the owner considers buying, from before they sign, since the approval screen shows for each instrument whether a price and a volume exist. The reader's watchlist already takes every instrument in a thesis to a news source (D-259).
  - **Consent.** Fiefs' instruments are a part of the list that the grant names on its own (D-16), and the install says that the plugin learns what the owner holds and what their fiefs may trade. A connector whose grant doesn't name that part receives holdings and model targets only, and a fief's page and its approval screen then say why its instruments have no price. A connector's upgrade that asks for the part waits for the owner's approval, as any upgrade that requests more does.
  - **The other answers.** Prices only from a fief's approval on: the provider never learns what the owner merely considers, the approval screen can't show a price for an instrument nobody holds, and a new fief's first orders wait for a sync. Or no change: the owner adds a fief's instruments to the connector's own list to watch (D-93), and until then its intents for them are denied.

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
- **[P-113] M1 ends with a scripted agent trading on the demo, and the rest follows it.** M1 is its nine criteria (D-233) and the demo (D-263, D-300), and nothing else is built before they hold. The owner's own sale during a kill and a scenario in manual mode stay in, since criteria 5 and 9 name them. What follows M1: reviews and feedback (D-298, D-299), moving a fief to a newer thesis version (D-301), and what only a real broker shows, a missing rate, a rebate and a corrected execution (D-288 to D-290). The other answers take the owner's sale and manual mode out of M1 too, which changes two of its criteria, or build everything decided so far before M1 is called done.

## Tensions

- **[T-7] Broker wall per sleeve vs GR-6 per agent.** If several fiefs share one linked account (P-11), the broker caps the sleeve, not each agent. An account or an AI Partition per fief (P-69) gives each agent its own bound. Depends on OQ-3 and OQ-20.

## Open questions

- **[OQ-3]** Can each IB Ireland linked account be a cash account with no margin, and is Autonomous Trading open to IB Ireland clients yet (R-35, R-36)?
- **[OQ-33]** How does a fief appear in the ledger: as a dimension of the ledger accounts inside an account (a sub-book), or as an account of its own, as a linked account per fief would make it (P-11)? M0's ledger holds no fiefs, so either is added without migrating what's stored.
- **[OQ-19]** Does live execution use the TWS API through IB Gateway, as paper trading does (D-251), with a person's login each week (R-34), or IBKR's AI connection inside an AI Partition (R-36)?
- **[OQ-20]** Broker-wall granularity and form: one linked account per offensive sleeve or per fief, or an AI Partition per fief? (T-7, P-11, P-69)
- **[OQ-38]** When an account's trading connection is gone for good, how does the owner end an order that was sent and never answered? D-292 lets the owner settle one only where the broker's open orders don't show it and the account matches the ledger, and without a connection the gateway can check neither, so the order's money stays reserved and its fief can't be re-approved or closed. Holding the money is the safe side; what is missing is an end. No decision says yet how a trading connection is removed. One answer, for when that is designed: removing a connection is refused while an order on its account is unsettled, which leaves only a connection the broker ends. Another, for that case: once the connection is removed for good, the owner states for each such order that it isn't open and didn't fill, and the account's final imported statement has to match the ledger with those orders taken as unfilled, in an owner session with no passkey as in D-292. It waits for the first real broker.
- **[OQ-39]** Where does the gateway learn the trading calendar of a real exchange? D-278, D-276 and D-260 count trading days and sessions. The gateway asks a port for them, and M1's only venue is the simulated broker, whose calendar is Monday to Friday. For real exchanges the answers are data shipped with OpenFief per exchange and year, rules computed per exchange as the Polish business-day calendar is (D-103), the trading connection's own hours, or the market-data connector. A wrong day costs little either way: an order rests at the broker until the next session (D-277), a request to approve expires a session early or late, and a price counts as one trading day older or younger. So a calendar that refuses past its last known day would stop every agent order for a small gain. It waits for the first real broker.
- **[OQ-40]** Should a price band (D-243) bound only the side that costs money? As built it rejects a limit further from the latest quote than its width on either side, so an agent can't leave a buy order well under the market, or a sale well above it, to wait for its price, and such an order can only fill at its limit or better. A band on one side only, a buy no more than the width above the quote and a sale no more than the width below, would let a long-term agent that wakes once a week rest its orders (D-260, D-298). It waits for the first model-driven agent.
- **[OQ-42]** Should the owner be able to match a transaction to a manual-mode intent by hand? D-291 takes an imported transaction as an intent's fill only where instrument, side and quantity match, and books everything else as the owner's own trade. An order the institution fills in parts, or one the owner changed while placing it, then never reaches its fief, and a match that took the wrong one of two like intents can't be put right. Matching by suggestion and confirmation, as transfers are matched (D-105), would cover those. It waits for the first real agent on an account with no trading connection.
- **[OQ-43]** How does a trading connection name the listing an order goes to? An instrument is an ISIN and a venue symbol (D-35), which is enough to hold it and too little to trade it: one ISIN can be listed on several exchanges, in several currencies and under one symbol, and a fief trades only what is quoted in its lease's currency (D-236). A price provider may also spell the symbol differently from the broker. Every such gap so far was closed the same way, by a mapping per connector that the owner confirms once: a ticker's ISIN (D-116), the exchange that prices an ambiguous ISIN (D-96), Ghostfolio's symbol (D-108). One answer is the same here: the instrument stays as it is, and each trading connection keeps, per instrument, the exchange, the currency and its own symbol, confirmed by the owner before a fief can name the instrument. Putting the exchange into the instrument would give every booked transaction and price a new key. It waits for the first real broker; the simulated broker's instruments each have one listing.
- **[OQ-44]** What happens to a fief's drawdown limit (D-246) when its prices fail it? A fief's value is known only from closes no older than five trading days and not under dispute (D-278, D-110), and three cases follow that the simulated broker never shows. A value that stays unknown for days leaves the limit unwatched while the agent goes on buying; one answer stops new buys after five trading days and raises an attention item, which adds a reason to D-248's list. A wrong high close raises the fief's highest value for good, since it is never reset (D-267); one answer computes it again from the stored values once the owner acknowledges the corrected price, as a correction of a fact and not a reset. A stock split looks like a fall and suspends the fief, which can then return only with a limit wider than a fall that never happened, so until the ledger books corporate actions such a fief is closed and proposed anew. It waits for the first real agent on real prices.
- **[OQ-45]** How does the owner kill when the database is down? A kill is asked for in an owner session, and sessions are read from PostgreSQL, so with the database down the gateway can still cancel and nobody can ask it to. In M1 the simulated broker lives in the same database and stops with it. One answer for a real broker is a command on the cluster, as the first passkey's link is (D-60). It waits for the first real broker.
