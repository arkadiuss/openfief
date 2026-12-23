---
title: Table tests of the Fief methods along P-24's edges and of what each needs of the fief's budget
status: active
sourceFile: internal/fiefs/fief_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:12:47.330Z'
id: TEST-fiefs-fief
type: test
---
Applies each Fief method to a fief in every state and checks the result against P-24; checks the guards: closing with a reservation or holdings, reserving outside active, booking to a closed or revoked fief, an unknown cause of a suspension, a lease below usage; and walks a suspended fief that still books its broker's fill and cancellation before it closes.