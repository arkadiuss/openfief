---
title: Adding an account from its source
status: active
sourceFile: internal/views/ui/accountsource_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-314 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T17:05:51.804Z'
id: TEST-ui-account-source
type: test
---
Reads the choices from a list of plugins, creates an account from each kind of source and opens the page as a viewer, over a fake core.