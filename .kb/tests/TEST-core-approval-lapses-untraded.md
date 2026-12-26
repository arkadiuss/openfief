---
title: A core with trading off closes the approvals that lapsed
status: active
sourceFile: cmd/core/fiefactivation_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-212 and D-239 in section 4 of docs/DESIGN.md, with the coordinator session's review finding on approvals that lapse while trading is off, 2026-12-26
  recorded_at: '2026-12-26T15:06:00.000Z'
id: TEST-core-approval-lapses-untraded
type: test
---
A core that starts with trading off over three fiefs approved long ago, one with records that make no sense, over PostgreSQL.