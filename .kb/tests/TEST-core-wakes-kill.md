---
title: A kill against a running agent, over PostgreSQL with a scripted runner
status: active
sourceFile: cmd/core/wakes_kill_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-239 and D-260 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T01:21:26.000Z'
id: TEST-core-wakes-kill
type: test
---
A kill between the core's last question and the agent's start, a kill while no core runs with another agent awake, calls before and during a kill, a switch that goes off or can't be read, a suspension, which refuses the calls, the end of the wake's time, and an intent under a kill.