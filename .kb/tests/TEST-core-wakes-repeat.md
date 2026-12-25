---
title: Wakes that reached no agent, over PostgreSQL
status: active
sourceFile: cmd/core/wakes_repeat_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260 as approved on 2026-12-25, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the wake of a fief that becomes active, 2026-12-25
  recorded_at: '2026-12-25T11:52:05.000Z'
id: TEST-core-wakes-repeat
type: test
---
A wake whose agent does not start, or whose core stops or is lost before the agent is awake, is tried again with its events, three times at most; what ends the tries; what the cap counts and by which clock; a stop that takes all its time; and an agent that starts between a kill and its event.