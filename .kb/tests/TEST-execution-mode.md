---
title: Tests of the intent's path in manual and draft_only mode and of the owner's sell-all intents
status: active
sourceFile: internal/execution/mode_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-235 to D-249 in section 4 of docs/DESIGN.md (branch ccr-10de05b3-q4kiz2), with the coordinator session's rulings on manual mode (P-70 not decided) and price bands (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-23T08:49:04.530Z'
id: TEST-execution-mode
type: test
---
Drives a manual fief's buy from its reservation through the owner, placed by hand, its order handed in and its fill booked to the fief; refuses a draft_only intent and reservation; makes the owner's sell-all intents for a suspended fief in every mode and checks their state, decision and reservation, and that a sell-all without an approval makes none.