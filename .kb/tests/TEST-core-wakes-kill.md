---
title: A kill against a running agent, over PostgreSQL with a scripted runner
status: active
sourceFile: cmd/core/wakes_kill_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The design session's readings of author decisions D-212 and D-260 in section 4 of docs/DESIGN.md, not the author's words, passed on by the coordinator session, 2026-12-24
  recorded_at: '2026-12-24T21:17:32.411Z'
id: TEST-core-wakes-kill
type: test
---
A kill between the core's last question and the agent's start, a kill while no core runs with another agent awake, calls before and during a kill, a switch that goes off or can't be read, a suspension, the end of the wake's time, and an intent under a kill.