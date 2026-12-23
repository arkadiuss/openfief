---
title: Table tests of the Fief methods along P-24's edges and of what each needs of the fief's budget
status: active
sourceFile: internal/fiefs/fief_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25 of docs/proposals/control-plane.md, 2026-12-23, pending the author's decision
  recorded_at: '2026-12-23T01:37:39.464Z'
id: TEST-fiefs-fief
type: test
---
Applies each Fief method to a fief in every state and checks the result against P-24; checks the guards: closing with a reservation or holdings, reserving or reserving a sale outside active, booking to a closed fief, handing over outside revoked or with a reservation open, an unknown cause of a suspension, a lease below usage; walks a suspended fief that books its broker's fill, cancellation and sale before it closes; checks that a breaching fill suspends an active fief only, for a lease breach past its reservation and for a reconciliation mismatch past its limit, the mismatch the headline when both are raised; walks a revoked fief that books a buy's and a sale's fill and a late fill its cancel confirmed, refuses the hand-over until every order is confirmed and every reservation ended, hands its holdings and their exit-fee reserve over at the time given, books nothing new after, takes a repeated fill as nothing and hands over idempotently; checks the hand-over's guards on unconfirmed orders and a missing time; checks that a sale past the holdings suspends an active fief for a reconciliation mismatch with its remainder unattributed, that a paid fee within the exit-fee reserve raises no breach and a release never suspends the fief, that a fee past the fee schedule suspends it for a reconciliation mismatch; that the fief keeps every breach on its history with its kind, cause and fill, a fief suspended for a lease breach taking the mismatch and a killed fief keeping its cause, and refuses an unknown breach; that every breach kind has a cause and an unknown stored one reads as a mismatch; which cause SuspensionFor and Raise give every combination of breaches; and that a top-up keeps the lease.