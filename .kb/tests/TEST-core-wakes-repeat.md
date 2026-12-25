---
title: Wakes that reached no agent, over PostgreSQL
status: active
sourceFile: cmd/core/wakes_repeat_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decision D-260 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the second review of the wakes and the design session's reading of a kill's events, 2026-12-25
  recorded_at: '2026-12-25T06:32:00.000Z'
id: TEST-core-wakes-repeat
type: test
---
A wake whose agent does not start, or whose core stops or is lost before the agent is awake, is tried again with its events, three times at most; what ends the tries; what the cap counts and by which clock; a stop that takes all its time; a pile of feedback beside fills; and an agent that starts between a kill and its event.