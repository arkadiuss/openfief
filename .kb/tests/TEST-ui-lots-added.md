---
title: Lots in a row and many at once on the account page
status: active
sourceFile: internal/views/ui/lotsadded_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-315 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T13:35:26.073Z'
id: TEST-ui-lots-added
type: test
---
Adds one lot after another, checks and confirms a list, sends one with a wrong line, replaces a lot and opens the page as a viewer, over a fake core.