---
title: A demo's reset empties what agents traded on it
status: active
sourceFile: cmd/demo-seed/trading_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-18, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the product's simulated broker, 2026-12-25
  recorded_at: '2026-12-25T00:58:02.982Z'
id: TEST-demo-seed-trading
type: test
---
Resets a demo with and without the schemas of the agents' trading on PostgreSQL, and checks that the command documented for emptying a demo by hand drops every schema that a reset does.