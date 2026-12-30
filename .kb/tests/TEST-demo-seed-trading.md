---
title: A demo's reset empties the core's schemas
status: active
sourceFile: cmd/demo-seed/coreschemas_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-161 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T14:36:18.000Z'
id: TEST-demo-seed-trading
type: test
---
Resets a demo with and without the core's schemas on PostgreSQL, and checks that they are there again, migrated and empty, and that the command documented for emptying a demo by hand drops every schema that a reset does.