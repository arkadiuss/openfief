---
title: An agent's server, over HTTP
status: active
sourceFile: sdk/go/openfief/agent_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-206, D-240, D-253 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the agent contract, 2026-12-26
  recorded_at: '2026-12-26T15:38:48.000Z'
id: TEST-sdk-go-serve-agent
type: test
---
One wake that makes every call; refused calls and intents; a wake the core doesn't let it read; a stop; the wake's time; a broken stream over HTTP/1.1 and HTTP/2; a second wake beside the first; callers other than the core; and an error, a panic and a refusal whose text reaches neither the core nor the log.