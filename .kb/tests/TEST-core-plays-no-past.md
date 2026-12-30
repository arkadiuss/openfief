---
title: A released core can't play a past
status: active
sourceFile: cmd/core/nopast_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-68, D-183 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T13:26:23.000Z'
id: TEST-core-plays-no-past
type: test
---
A core built without the tag has no program that plays a past, no part that sets the clock of one, and neither the software passkey nor the scripted agent's script linked in.