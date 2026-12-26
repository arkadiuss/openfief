---
title: What stops a wake, and what goes wrong around one, over PostgreSQL with a scripted runner
status: active
sourceFile: cmd/core/wakes_stop_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260 as approved on 2026-12-25, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the wake of a fief that becomes active, 2026-12-25
  recorded_at: '2026-12-25T11:52:05.000Z'
id: TEST-core-wakes-stop
type: test
---
Agents switched off, permissions no longer SpiceDB's and a kill while an agent runs, a stop that fails and is asked for again, a core paused between a wake's record and its agent, looks and stops that don't pile up, a flood of events, an event that breaks the agent, an event that arrives as the switch is read, a reference that can't be stored, a schedule changed while a wake waits, and each promise of the runner's, kept and broken.