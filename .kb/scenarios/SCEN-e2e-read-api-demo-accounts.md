---
title: With a script token the read API lists the demo accounts, valued through today
status: active
origin:
  kind: agent
  ref: Author decision D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T11:59:43.000Z'
id: SCEN-e2e-read-api-demo-accounts
type: scenario
---
Given the demo dataset loaded, when a script token is issued with /core token issue inside the core pod and the client pod calls GET /v1/accounts with it, then the answer lists exactly the demo's accounts in ID order, and GET /v1/valuation-status reports each valued through today in Europe/Warsaw with nothing pending or running.