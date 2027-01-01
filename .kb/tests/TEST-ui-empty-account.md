---
title: An account without data and its first step
status: active
sourceFile: internal/views/ui/emptyaccount_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-314 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T16:42:19.857Z'
id: TEST-ui-empty-account
type: test
---
Opens an account without data fed by hand, by files, by a sync in each state and by nothing, as the owner and as a viewer, and starts a sync, over a fake core.