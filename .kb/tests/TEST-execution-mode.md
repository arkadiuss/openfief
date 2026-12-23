---
title: Tests of a changed mode's effect on open intents, the manual path, draft_only and the sell-all's intents
status: active
sourceFile: internal/execution/mode_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:09.193Z'
id: TEST-execution-mode
type: test
---
Changes the mode between every pair of the four with the fief's intent submitted, reserved, awaiting or routed, in an active and a suspended fief, and checks the intent, its reservation and which steps then route it; refuses a routing step under a lowered mode, with a suspended, another or no fief; refuses a lowering that leaves out an open reservation's intent; drives a manual fief's buy through placement by hand and its handed-in fill; refuses a draft_only intent and reservation; makes the sell-all's intents in every mode with and without a trading connection; and checks what its orders left unsold.