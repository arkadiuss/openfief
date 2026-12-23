---
title: Fiefs and execution
description: The pure domain code of the control plane's first pieces, a fief's lifecycle and lease arithmetic and an intent's way through its order to reconciled fills, as the undecided proposals P-12, P-13, P-24 and P-25 describe them, with the simulated broker that tests them.
covers:
  - internal/fiefs/**
  - internal/execution/**
---

A [fief](../glossary.md) is a revocable capital lease from an offensive sleeve to one agent for one thesis, and the [lease](../glossary.md) is the limit GR-6 holds. An agent trades by sending an [intent](../glossary.md), which the gateway turns into a broker [order](../glossary.md) and whose [fills](../glossary.md) it books against the fief. None of this is decided. The two packages here implement the control plane's proposals ([control-plane.md](../proposals/control-plane.md)) as pure functions so that the author can read them next to the questions they raise; nothing in the product calls them, and each decision the author makes may change them.

## Concepts

**The fief lifecycle (P-24).** A fief is proposed, approved by the owner, then activated, which issues its token and opens its lease. Only an active fief reserves, for a buy or a sale. A kill, a lease breach, the drawdown breaker or a reconciliation mismatch suspends it, keeping its holdings (`Fief.Suspension` says which); only the owner makes it active again or revokes it. A lease change is its own edge, from active to active. It closes once its holdings are exited and nothing is reserved; closing never sells. Every edge of the diagram is a method of `fiefs.Fief`, and `fiefs.Transition` refuses every other pair of a state and an event with a `*fiefs.TransitionError`.

A revoke withdraws the fief's authority for good, and the gateway cancels its working orders. A revoked fief starts no sale, but its fills are still booked, a sale's included. Each cancel's confirmation carries the cumulative quantity the broker filled, and `Fief.ReleaseUnfilled` releases only what it confirms unfilled; what it confirms filled stays reserved until the broker's late reports of those fills are booked. `Fief.HandOver` passes the holdings to the owner, outside any fief, at a time the caller passes in: it is refused until every one of the fief's orders is confirmed cancelled or filled and no reservation is left, and it is idempotent, recording `HandedOverAt` once. After it nothing more is booked to the fief: revoked stays the final state, and the hand-over is the last thing that happens in it.

```mermaid
stateDiagram-v2
  [*] --> proposed: Propose
  proposed --> approved: Approve
  proposed --> closed: Reject, Withdraw
  approved --> active: Activate
  approved --> closed: Expire
  active --> active: ChangeLease
  active --> suspended: Suspend
  suspended --> active: Reapprove
  active --> revoked: Revoke
  suspended --> revoked: Revoke
  active --> closed: Close
  suspended --> closed: Close
```

**The budget (P-11 (c), P-12, P-13).** A fief's [budget](../glossary.md) holds its lease and what uses it: what its [reservations](../glossary.md) hold, the cost of its holdings' lots, their [exit-fee reserve](../glossary.md), and its shortfall, the fees and realized losses not yet won back, one number with no order between them. A reservation is made as soon as the policy allows the intent, before any approval, so two approvals can never race past the lease. A buy's fill moves its cost and fee from the reservation into the holdings' cost and the shortfall, and a sale's gain fills the shortfall first, with whatever passes the lease swept to the offensive sleeve; releasing a reservation, after a confirmed cancel's late fills are booked, a denial, an expiry, a kill before routing or the final fill, returns what it still holds. Market value never counts. A top-up fills the shortfall and never raises the lease.

**The round trip (P-13).** A buy reserves its notional, its fee allowance and the exit-fee reserve: the fee of selling the units it buys at its limit, which a [fee schedule](../glossary.md) (`fiefs.FeeSchedule`) passed in by the caller estimates, so no fief reaches a fully used lease without the exit of what it holds covered. Each of the buy's fills moves its units' share of that reserve to the holding (`Budget.ExitReserve`), where it stays in the usage while the fief holds the units. A sale reserves its units, so two sales never sell the same units, and its estimated fee, the larger of what the agent expects and the schedule's fee for its units at its limit. It claims its units' share of the holding's exit-fee reserve, pro rata to the units no other sale reserved, and reserves of the lease only what its estimated fee is more than that share: nothing is offset by what the units are expected to bring. An agent may split an exit, but an extra order's fee beyond the reserve must fit what is available or the sale is refused; a sale of every unit no other sale reserved, the holding's one complete exit, is never refused for its fee and reserves at most what is available. Every share is computed exactly and rounded once, down, to 8 places (REQ-kernel-decimal-quotient), and what is left of the reserve stays exactly, so it never leaks and never goes negative.

A fill is one record, its quantity, price and fee, keyed by the broker's execution ID and booked at once: the same fill reported again changes nothing. A sale's fee is paid from the exit-fee reserve the sale claimed first, then from the fee it reserved for itself; paying it moves reserved usage to the shortfall and leaves the usage as it was, so the 10 PLN fee of a 1-unit fill of a 998-unit exit is paid in full by the exit's 10 PLN reserve, with no breach, on a lease used to the last grosz. A fee more than both is booked whole, and split by whose it is: more than the schedule's fee for the fill itself, its units at its price, is `past_fee_schedule`, the broker charging past a stale table, a reconciliation mismatch since the agent didn't overspend; within it, the agent's reservation held too little, `past_reservation`, a lease breach. A confirmed cancel gives a sale's unfilled units back, keeps of its fees what the schedule charges for the units the broker confirmed filled and hasn't reported yet, and gives the rest of the exit-fee reserve back to the holding; releasing a sale gives back the reserve of units it didn't sell, and releases what is left once every unit is sold. A holding sold to none releases its reserve. So a release, whole or of the unfilled part, only ever lowers the usage or leaves it, never raises the exit-fee reserve, and never breaches: a cancel never breaches, and breaches are judged on fills alone.

Nothing the fief asks for, a reservation, a sale reservation or a lease change, takes its usage past the lease: it is refused. A fill is the broker's fact, so it is always booked: one past its limit, past its order's remaining units or what its cancel confirmed, past what its reservation still held, past the fee schedule or past the fief's holdings, or one that takes the usage past the lease, comes back with a `fiefs.Breach` in its `fiefs.Booking`, and an active fief moves to suspended. The breaches are a closed set: `fiefs.Breach.Cause` switches over every one with no default, so the exhaustive linter fails a new one without a cause, the fief refuses a breach outside the set, and only `fiefs.StoredCause`, for data read back from storage, falls back to a reconciliation mismatch. `past_lease` and `past_reservation`, which the agent's own spending causes, suspend it for a lease breach (`lease_breach`); `past_limit`, `past_order`, `past_holdings` and `past_fee_schedule`, where the broker's report disagrees with the intent, the order, the holdings or the fee schedule, suspend it for a reconciliation mismatch (`reconciliation_mismatch`). When both kinds are raised, the mismatch is the suspension's headline (`fiefs.SuspensionFor`), also when it comes after a lease breach suspended the fief: the fief's own figures can't be trusted until the reconciler has looked, and the cause must not read as a breach a top-up clears. The fief keeps every breach on its history (`Fief.Breaches`), each with its kind, its cause and the fill that raised it, those raised while it is suspended or revoked too, so the owner sees all of them; the audit log (P-18) is outside these packages. A sale of more units than the fief holds (`past_holdings`) gives up only the units and lots the fief held and their pro rata share of the proceeds, computed exactly and rounded once, down, to 8 decimal places, and keeps the whole fee; the rest, the units past its holdings and the broker's proceeds less the fief's share, is the booking's `Unattributed`, exact, so the share and the remainder add up to the broker's fill to the last digit. The fief's holdings never go below none: no shorts (P-11 (d)). The account's ledger books the whole fill, outside these packages. A budget refuses amounts in another currency, and a lease cannot be lowered below what the fief uses; both are open questions to the author (Q21 and Q22).

**The intent and order lifecycles (P-25).** P-25 is two machines linked by the order. The intent's: submitted, then rejected or reserved; awaiting the owner or routed; released outright when it is denied, or killed or expired before it is routed, or rejected by the broker. The order's starts from a routed intent: working once the broker accepts it, or cancelled when a kill or an expiry is confirmed before the broker accepted it. A working order is partially filled and filled, or cancelled by the agent, a kill or its expiry; the cancel's confirmation carries the cumulative filled quantity (`Order.ConfirmedFilled`), and only what it confirms unfilled is released (`Order.Unfilled`). A confirmation of more units than the order had is the broker's fact and is accepted: it marks the order for the reconciler and returns `past_order`, which the gateway passes to `Fief.Raise` to suspend the fief for a reconciliation mismatch. A negative one is refused as invalid input; the broker adapter rejects it at the boundary and raises an attention item, so the domain never sees one. A cancelled or filled order still takes a late fill: one within what the cancel confirmed is normal and raises nothing, and one beyond it, or beyond a filled order's quantity, is booked with `past_order` and marks the order for the reconciler (`Order.ForReconciler`). A filled or cancelled order is committed to the ledger once its confirmed fills are all booked (`Order.Pending`), and reconciled with the broker. `execution.Intent`'s and `execution.Order`'s methods take each edge and refuse the rest with a `*execution.TransitionError` or `*execution.OrderTransitionError`. A fill is partial while units are left and final when it fills the rest; a fill past the limit or the order's remaining units is booked as a fact and returns the breach for the fief, and a fill whose execution ID is already booked comes back `Repeated`, changing nothing. Every intent is a limit order: it cannot be written without a limit price. For the M1 gateway: the gateway assigns the broker order ID itself (TWS takes the client's ID) and stores it on the intent before it sends the order, so a routed intent always has an order ID that a kill or a hand-over can cancel.

The intent's machine, then the order's, which starts from a routed intent:

```mermaid
stateDiagram-v2
  [*] --> submitted: Submit
  submitted --> rejected: Reject
  submitted --> reserved: Reserve
  reserved --> awaiting_approval: AwaitApproval
  reserved --> routed: AutoApprove
  reserved --> released: Kill, Expire
  awaiting_approval --> routed: Approve
  awaiting_approval --> released: Deny, Expire, Kill
  routed --> released: BrokerReject
  routed --> working: Accept
  routed --> cancelled: CancelBeforeAccept (kill or expiry)
  working --> partially_filled: Fill
  partially_filled --> partially_filled: Fill
  working --> filled: Fill (final)
  partially_filled --> filled: Fill (final)
  working --> cancelled: Cancel, Kill, Expire
  partially_filled --> cancelled: Cancel, Kill, Expire
  cancelled --> cancelled: LateFill
  filled --> filled: LateFill
  filled --> committed: Commit
  cancelled --> committed: Commit
  committed --> reconciled: Reconcile
```

**The policy decision (P-26).** `execution.PolicyDecision` is only the value: allow, deny or needs approval, the rule IDs it matched, the policy version, and the reservation once the lease made one. A deny always names the rule that made it. The engine that would produce it (P-11 (d)) is not chosen.

## How it works

`internal/fiefs` and `internal/execution` are domain packages ([code organization](../dev/code-organization.md)): pure functions over values, every amount a `kernel.Money` and every quantity a `kernel.Quantity`, no clock and no I/O. `fiefs` reads `ledger` for the cost of a fief's lots (`fiefs.LotsCost`, `Budget.CheckLots`), and `execution` reads `ledger` for instruments and `fiefs` for the fief and reservation an intent names. Every operation returns a new value and leaves the old one as it was, so a refused one changes nothing. All amounts of a budget are in its lease's currency; converting is not its job. `execution` names the breaches a fill raises with `fiefs.Breach`, so the gateway passes them to `fiefs.Fief.Commit` or `Sell` with the fill, and the fief suspends itself in one place.

`internal/execution/brokertest` is the in-process simulated broker P-27 asks for next to the paper account, with `brokertest.FlatFee`, a synthetic fee schedule of its flat fee: one cash balance, made-up instruments with `XSSIMU` ISINs, limit orders it accepts only when free cash or free units cover them, fills the test asks for at prices it scripts, each with an execution ID, cancellations that release what an order held and confirm the cumulative filled quantity, `FillLate` and `Deliver`, which hold a fill's execution report back so that a cancel's confirmation overtakes it, and `ManualTrade`, which books a trade no order made, for the reconciliation tests to come. It opens no connection and dates its fills from a start time it is given.

## Decisions

Nothing here is decided. It follows P-11 (c) and (d), P-12, P-13, P-24, P-25, P-26 and P-27 of [control-plane.md](../proposals/control-plane.md), under GR-6, and touches the open questions OQ-11 (what GR-6 measures), OQ-16 (what a kill does to holdings) and OQ-33 (how a fief appears in the ledger).

## Verification

- Every pair of a state and an event of P-24 and of each of P-25's two machines, and every event against the link from a routed intent to its order, is a table test against a copy of each diagram written out in the test ([lifecycle_test.go](../../internal/fiefs/lifecycle_test.go), [lifecycle_test.go](../../internal/execution/lifecycle_test.go)), and again through the methods of `Fief`, `Intent` and `Order` ([fief_test.go](../../internal/fiefs/fief_test.go), [intent_test.go](../../internal/execution/intent_test.go)).
- The budget's cases, its breaches and its refusals are table tests ([lease_test.go](../../internal/fiefs/lease_test.go)), among them the round trip on a lease of 5,000 PLN: a buy that leaves it fully used with its 10 PLN exit-fee reserve, then a sale of all its units whose first 1-unit fill carries the whole 10 PLN fee, then a cancel, with no breach and a consistent end; a buy refused because its exit doesn't fit; the reserve's pro rata moves, rounded once, down; the split of a fee past the reservation between `past_fee_schedule` and `past_reservation`; a release of what a cancel left unfilled, a late fill's fee kept for it; and a repeated fill. A property test applies 300 seeded random sequences of reservations, sale reservations, fills, sales (some past the holdings), repeated fills, releases, releases of the unfilled part, top-ups and lease changes under two fee schedules, checking after every step that nothing is negative, that no exit-fee reserve outlives its holding, that no request takes the usage past the lease, that a fill that does reports it, that no release, of any reservation and any unfilled part, raises the usage or the exit-fee reserve, and that a repeated fill changes nothing; another enumerates over 40,000 sequences that end in a cancel, under both schedules, sales at limits and fees that fit or not with fills that charge fees at a loss, the cost or a gain, and buys, and checks that neither the release of the unfilled part nor the release of the reservation raises the usage or the exit-fee reserve ([lease_property_test.go](../../internal/fiefs/lease_property_test.go)). A sale past the holdings has its pro rata share and exact remainder tested. The fief's suspension on a breach and its cause, the precedence of a reconciliation mismatch over a lease breach, its history of every breach, every breach's cause, its sale past its holdings, the round trip that breaches nowhere and a fee no reserve covers that breaches on its fill, and a revoked fief's hand-over after a late fill have their own tests ([fief_test.go](../../internal/fiefs/fief_test.go)).
- The order's late fills, its cancel confirmations, a confirmation of more units than the order had suspending the fief for a reconciliation mismatch, and the orders a hand-over counts as confirmed are tests of `Order` ([intent_test.go](../../internal/execution/intent_test.go)).
- The simulated broker has its own table tests, one of which drives a buy through it and a fief's budget, from the reservation to the reconciled order, and another a revoked fief's buy whose cancel's confirmation overtakes an execution report, to the hand-over ([brokertest_test.go](../../internal/execution/brokertest/brokertest_test.go)).

## Not built yet

Everything around these packages: the gateway, the policy engine, approvals, tokens, the audit log, storage, reconciliation and any page, all of which wait for the author's decisions on the proposals.
