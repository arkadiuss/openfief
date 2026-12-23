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
Applies each Fief method to a fief in every state and checks the result against P-24; checks the guards: closing with a reservation or holdings, reserving or reserving a sale outside active, booking to a closed fief, handing over outside revoked or with a reservation open, an unknown cause of a suspension, a lease below usage; walks a suspended fief that books its broker's fill, cancellation and sale before it closes; checks that a breaching fill suspends an active fief only; walks a revoked fief that books a buy's and a sale's fill and a late fill its cancel confirmed, refuses the hand-over until every order is confirmed and every reservation ended, hands its holdings over at the time given, books nothing new after, takes a repeated fill as nothing and hands over idempotently; checks the hand-over's guards on unconfirmed orders and a missing time; checks that a sale past the holdings and a release that breaches the lease suspend an active fief; and checks that a top-up keeps the lease.