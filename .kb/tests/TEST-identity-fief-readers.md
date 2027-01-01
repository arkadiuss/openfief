---
title: Test a reader's pages against the real SpiceDB
status: active
sourceFile: internal/identity/spicedb/fiefreaders_contract_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-297 and D-300 in docs/DESIGN.md, and the coordinator session's brief on who reads a fief, 2026-12-31
  recorded_at: '2026-12-31T20:27:53.078Z'
id: TEST-identity-fief-readers
type: test
---
Lists the fiefs and reads each as a viewer and a demo's visitor while the real SpiceDB holds each grant, and after it ended.