---
title: The pages on which the owner changes a fief
status: active
sourceFile: internal/views/ui/fiefchanges_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-236, D-239, D-265 and D-270 in section 4 of docs/DESIGN.md with the screens the author approved and the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-31T15:19:28.095Z'
id: TEST-ui-fief-changes
type: test
---
Opens and sends every form over a fake core, with wrong fields, refusals of every kind, no answer, trading off, a viewer and a software passkey, and reads the log. Checks beside which forms the page says how many open orders stay, and when it says nothing.