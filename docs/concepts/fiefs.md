---
title: Fiefs and execution
description: The pure domain code of the control plane's first pieces, a fief's lifecycle and lease arithmetic and an intent's way to a reconciled fill, as the undecided proposals P-12, P-13, P-24 and P-25 describe them, with the simulated broker that tests them.
covers:
  - internal/fiefs/**
  - internal/execution/**
---

A [fief](../glossary.md) is a revocable capital lease from the offensive sleeve to one agent for one thesis, and the [lease](../glossary.md) is the limit GR-6 holds. An agent trades by sending an [intent](../glossary.md), which the gateway turns into a broker [order](../glossary.md) and whose [fills](../glossary.md) it books against the fief. None of this is decided. The two packages here implement the control plane's proposals ([control-plane.md](../proposals/control-plane.md)) as pure functions so that the author can read them next to the questions they raise; nothing in the product calls them, and each decision the author makes may change them.

## Concepts

**The fief lifecycle (P-24).** A fief is proposed, approved by the owner, then activated, which issues its token and opens its lease. Only an active fief reserves. A kill, a lease breach, the drawdown breaker or a reconciliation mismatch suspends it, keeping its holdings; only the owner makes it active again or revokes it. It closes once its holdings are exited and nothing is reserved. Every edge of the diagram is a method of `fiefs.Fief`, and `fiefs.Transition` refuses every other pair of a state and an event with a `*fiefs.TransitionError`.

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

**The budget (P-11 (c), P-12, P-13).** A fief's [budget](../glossary.md) holds its lease and what uses it: the notional its [reservations](../glossary.md) hold, the cost of its holdings' lots, and its fees and realized losses not yet won back. That sum never exceeds the lease and no part of it is negative. An intent's notional is reserved as soon as the policy allows it, before any approval, so two approvals can never race past the lease. A fill moves its cost and fee from the reservation into the holdings' cost and the fees, so the usage stays the same; releasing a reservation, after a cancel, a denial, an expiry, a kill or the final fill, returns what it still holds. Market value never counts: a sale's proceeds return to the available amount only up to the lease, the rest is swept to the offensive sleeve, and a loss shrinks what the agent can redeploy until a later gain or a top-up wins it back.

**The intent lifecycle (P-25).** One diagram covers an intent and the order made of it: submitted, then rejected or reserved; awaiting the owner or routed; working at the broker; partially filled and filled, or cancelled with its unfilled notional released; committed to the ledger and reconciled with the broker. `execution.Intent`'s methods take each edge and refuse the rest with a `*execution.TransitionError`; a fill is partial while units are left and final when it fills the rest, and a fill beyond the limit or the order's quantity is refused. Every intent is a limit order: it cannot be written without a limit price.

**The policy decision (P-26).** `execution.PolicyDecision` is only the value: allow, deny or needs approval, the rule IDs it matched, the policy version, and the reservation once the lease made one. A deny always names the rule that made it. The engine that would produce it (P-11 (d)) is not chosen.

## How it works

`internal/fiefs` and `internal/execution` are domain packages ([code organization](../dev/code-organization.md)): pure functions over values, every amount a `kernel.Money` and every quantity a `kernel.Quantity`, no clock and no I/O. `fiefs` reads `ledger` for the cost of a fief's lots (`fiefs.LotsCost`, `Budget.CheckLots`), and `execution` reads `ledger` for instruments and `fiefs` for the fief and reservation an intent names. Every operation returns a new value and leaves the old one as it was, so a refused one changes nothing. All amounts of a budget are in its lease's currency; converting is not its job.

`internal/execution/brokertest` is the in-process simulated broker P-27 asks for next to the paper account: one cash balance, made-up instruments with `XSSIMU` ISINs, limit orders it accepts only when free cash or free units cover them, fills the test asks for at prices it scripts, cancellations that release what an order held, and `ManualTrade`, which books a trade no order made, for the reconciliation tests to come. It opens no connection and dates its fills from a start time it is given.

## Decisions

Nothing here is decided. It follows P-11 (c) and (d), P-12, P-13, P-24, P-25, P-26 and P-27 of [control-plane.md](../proposals/control-plane.md), under GR-6, and touches the open questions OQ-11 (what GR-6 measures), OQ-16 (what a kill does to holdings) and OQ-33 (how a fief appears in the ledger).

## Verification

- Every pair of a state and an event of P-24 and P-25 is a table test, against a copy of each diagram written out in the test ([lifecycle_test.go](../../internal/fiefs/lifecycle_test.go), [lifecycle_test.go](../../internal/execution/lifecycle_test.go)), and again through the methods of `Fief` and `Intent` ([fief_test.go](../../internal/fiefs/fief_test.go), [intent_test.go](../../internal/execution/intent_test.go)).
- The budget's cases are table tests ([lease_test.go](../../internal/fiefs/lease_test.go)), and a property test applies 300 seeded random sequences of reservations, fills, releases, sales, top-ups and lease changes, checking after every step that the usage never exceeds the lease and nothing is negative ([lease_property_test.go](../../internal/fiefs/lease_property_test.go)).
- The simulated broker has its own table tests, one of which drives an intent through it from routed to reconciled ([brokertest_test.go](../../internal/execution/brokertest/brokertest_test.go)).

## Not built yet

Everything around these packages: the gateway, the policy engine, approvals, tokens, the audit log, storage, reconciliation and any page, all of which wait for the author's decisions on the proposals.
