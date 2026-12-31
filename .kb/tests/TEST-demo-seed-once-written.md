---
title: A demo reset puts back what a running core needs
status: active
sourceFile: cmd/demo-seed/coreschemas_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-161, D-209 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's review of the demo's reseed, 2026-12-30
  recorded_at: '2026-12-30T17:26:41.000Z'
id: TEST-demo-seed-once-written
type: test
---
A reset under a core leaves the grants' cutover noted as done, and creates again the tables of a schema that was made while the reset waited for the demo marker.