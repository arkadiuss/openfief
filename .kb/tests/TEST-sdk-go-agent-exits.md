---
title: An agent that goes on after its wake exits
status: active
sourceFile: sdk/go/openfief/agent_exit_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-206, D-240, D-253, D-260 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the agent contract, 2026-12-26
  recorded_at: '2026-12-26T18:01:34.000Z'
id: TEST-sdk-go-agent-exits
type: test
---
A WakeFunc that ignores the end of its context, after a stop whose answer the core didn't wait for, after the wake's time and after a broken stream; and WakeFuncs that return in time, after which the next wake runs.