---
title: First data on the overview and in the wizard
status: active
sourceFile: internal/views/ui/firststeps_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-314 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T17:36:12.020Z'
id: TEST-ui-first-steps
type: test
---
Opens the overview and the wizard with accounts that have no data, one that has and one that syncs, as the owner and as viewers who may see all or one of them, over a fake core.