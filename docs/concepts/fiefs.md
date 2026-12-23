---
title: Fiefs and execution
description: The pure domain code of the control plane's first pieces, a fief's lifecycle and lease arithmetic and an intent's way through its order to reconciled fills, as the undecided proposals P-12, P-13, P-24 and P-25 describe them, with the simulated broker that tests them.
covers:
  - internal/fiefs/**
  - internal/execution/**
---

A [fief](../glossary.md) is a revocable capital lease from an offensive sleeve to one agent for one thesis, and the [lease](../glossary.md) is the limit GR-6 holds. An agent trades by sending an [intent](../glossary.md), which the gateway turns into a broker [order](../glossary.md) and whose [fills](../glossary.md) it books against the fief. None of this is decided. The two packages here implement the control plane's proposals ([control-plane.md](../proposals/control-plane.md)) as pure functions so that the author can read them next to the questions they raise; nothing in the product calls them, and each decision the author makes may change them.

## Concepts

**The fief lifecycle (P-24).** A fief is proposed, approved by the owner, then activated, which issues its token and opens its lease. Only an active fief reserves, for a buy or a sale. A kill, a lease breach, the drawdown breaker or a reconciliation mismatch suspends it, keeping its holdings; only the owner makes it active again or revokes it. A lease change is its own edge, from active to active. It closes once its holdings are exited and nothing is reserved; closing never sells. Every edge of the diagram is a method of `fiefs.Fief`, and `fiefs.Transition` refuses every other pair of a state and an event with a `*fiefs.TransitionError`.

A revoke withdraws the fief's authority for good, and the gateway cancels its working orders. A revoked fief starts no sale, but a fill that arrives before a cancel is confirmed is still booked, a sale's included, and each confirmed cancel releases what it left unfilled. Once no reservation is left, `Fief.HandOver` passes its holdings to the owner, outside any fief, and nothing more is booked to it: revoked stays the final state, and the hand-over is the last thing that happens in it.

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

**The budget (P-11 (c), P-12, P-13).** A fief's [budget](../glossary.md) holds its lease and what uses it: what its [reservations](../glossary.md) hold, the cost of its holdings' lots, and its shortfall, the fees and realized losses not yet won back, one number with no order between them. A buy's reservation holds its notional and its fee allowance. A sale's holds its fee allowance and the units it sells, so two sales never sell the same units; it uses only the part of its fee that its units at the limit price would not bring, so a fief that used its whole lease can still exit, and a sale whose fee is more than its proceeds at the limit and what is available is refused. A reservation is made as soon as the policy allows the intent, before any approval, so two approvals can never race past the lease. A buy's fill moves its cost and fee from the reservation into the holdings' cost and the shortfall, and a sale's net proceeds fill the shortfall first, with whatever passes the lease swept to the offensive sleeve; releasing a reservation, after a confirmed cancel, a denial, an expiry, a kill before routing or the final fill, returns what it still holds. Market value never counts. A top-up fills the shortfall and never raises the lease.

Nothing the fief asks for, a reservation, a sale reservation or a lease change, takes its usage past the lease: it is refused. A fill is the broker's fact, so it is always booked: one past its limit, past its order's remaining units or past what its reservation still held, or one that takes the usage past the lease, comes back with a `fiefs.Breach` in its `fiefs.Booking`, and an active fief moves to suspended for a lease breach. A budget refuses amounts in another currency, and a lease cannot be lowered below what the fief uses; both are open questions to the author (Q21 and Q22).

**The intent and order lifecycles (P-25).** P-25 is two machines linked by the order. The intent's: submitted, then rejected or reserved; awaiting the owner or routed; released outright when it is denied, or killed or expired before it is routed, or rejected by the broker. The order's starts from a routed intent: working once the broker accepts it, or cancelled when a kill or an expiry is confirmed before the broker accepted it. A working order is partially filled and filled, or cancelled by the agent, a kill or its expiry, and only what the broker confirms unfilled is released; a filled or cancelled order is committed to the ledger and reconciled with the broker. `execution.Intent`'s and `execution.Order`'s methods take each edge and refuse the rest with a `*execution.TransitionError` or `*execution.OrderTransitionError`. A fill is partial while units are left and final when it fills the rest; a fill past the limit or the order's remaining units is booked as a fact and returns the breach for the fief. Every intent is a limit order: it cannot be written without a limit price.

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
  filled --> committed: Commit
  cancelled --> committed: Commit
  committed --> reconciled: Reconcile
```

**The policy decision (P-26).** `execution.PolicyDecision` is only the value: allow, deny or needs approval, the rule IDs it matched, the policy version, and the reservation once the lease made one. A deny always names the rule that made it. The engine that would produce it (P-11 (d)) is not chosen.

## How it works

`internal/fiefs` and `internal/execution` are domain packages ([code organization](../dev/code-organization.md)): pure functions over values, every amount a `kernel.Money` and every quantity a `kernel.Quantity`, no clock and no I/O. `fiefs` reads `ledger` for the cost of a fief's lots (`fiefs.LotsCost`, `Budget.CheckLots`), and `execution` reads `ledger` for instruments and `fiefs` for the fief and reservation an intent names. Every operation returns a new value and leaves the old one as it was, so a refused one changes nothing. All amounts of a budget are in its lease's currency; converting is not its job. `execution` names the breaches a fill raises with `fiefs.Breach`, so the gateway passes them to `fiefs.Fief.Commit` or `Sell` with the fill, and the fief suspends itself in one place.

`internal/execution/brokertest` is the in-process simulated broker P-27 asks for next to the paper account: one cash balance, made-up instruments with `XSSIMU` ISINs, limit orders it accepts only when free cash or free units cover them, fills the test asks for at prices it scripts, cancellations that release what an order held, and `ManualTrade`, which books a trade no order made, for the reconciliation tests to come. It opens no connection and dates its fills from a start time it is given.

## Decisions

Nothing here is decided. It follows P-11 (c) and (d), P-12, P-13, P-24, P-25, P-26 and P-27 of [control-plane.md](../proposals/control-plane.md), under GR-6, and touches the open questions OQ-11 (what GR-6 measures), OQ-16 (what a kill does to holdings) and OQ-33 (how a fief appears in the ledger).

## Verification

- Every pair of a state and an event of P-24 and of each of P-25's two machines, and every event against the link from a routed intent to its order, is a table test against a copy of each diagram written out in the test ([lifecycle_test.go](../../internal/fiefs/lifecycle_test.go), [lifecycle_test.go](../../internal/execution/lifecycle_test.go)), and again through the methods of `Fief`, `Intent` and `Order` ([fief_test.go](../../internal/fiefs/fief_test.go), [intent_test.go](../../internal/execution/intent_test.go)).
- The budget's cases, its breaches and its refusals are table tests ([lease_test.go](../../internal/fiefs/lease_test.go)), and a property test applies 300 seeded random sequences of reservations, sale reservations, fills, sales, releases, top-ups and lease changes, checking after every step that nothing is negative, that no request takes the usage past the lease, and that a fill that does reports it ([lease_property_test.go](../../internal/fiefs/lease_property_test.go)). The fief's suspension on a breach and a revoked fief's hand-over have their own tests ([fief_test.go](../../internal/fiefs/fief_test.go)).
- The simulated broker has its own table tests, one of which drives a buy through it and a fief's budget, from the reservation to the reconciled order ([brokertest_test.go](../../internal/execution/brokertest/brokertest_test.go)).

## Not built yet

Everything around these packages: the gateway, the policy engine, approvals, tokens, the audit log, storage, reconciliation and any page, all of which wait for the author's decisions on the proposals.
