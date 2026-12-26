---
title: A wake outlives the read timeout
status: active
sourceFile: sdk/go/openfief/agent_timeout_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-206, D-240, D-253 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the agent contract, 2026-12-26
  recorded_at: '2026-12-26T15:38:48.000Z'
id: TEST-sdk-go-agent-long-wake
type: test
---
A wake of ten times the server's read timeout, over HTTP/1.1 and HTTP/2.