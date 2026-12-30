---
title: The account for agents opens with the broker's cash
status: active
sourceFile: internal/demo/demo_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T11:58:14.000Z'
id: TEST-demo-agents-account
type: test
---
The account kept for agents opens on go-live with the cash the simulated broker opens it with, and with nothing else.