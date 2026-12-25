---
title: Old events and wakes are forgotten, over PostgreSQL
status: active
sourceFile: cmd/core/wakes_forget_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-211, D-212 and D-260 in section 4 of docs/DESIGN.md, with the coordinator session's answers on how long events and wakes are kept, 2026-12-25
  recorded_at: '2026-12-25T01:10:38.502Z'
id: TEST-core-wakes-forget
type: test
---
Events told, set aside, waiting and in an open wake, and wakes that are done, failed and open, as 90 days, a year and more pass; and a backlog longer than one transaction deletes.