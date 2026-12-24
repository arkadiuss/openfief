---
title: What stops a wake, and what goes wrong around one, over PostgreSQL with a scripted runner
status: active
sourceFile: cmd/core/wakes_stop_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-212, D-260 and D-261 in section 4 of docs/DESIGN.md, with the coordinator session's findings F1 to F8 from the review of the first slice of orchestration, 2026-12-24
  recorded_at: '2026-12-24T19:01:37.057Z'
id: TEST-core-wakes-stop
type: test
---
Agents switched off, permissions no longer SpiceDB's and a kill while an agent runs, a stop that fails and is asked for again, a core paused between a wake's record and its agent, looks and stops that don't pile up, a flood of events, an event that breaks the agent, feedback that arrives as the switch is read, a reference that can't be stored, a schedule changed while a wake waits, and each promise of the runner's, kept and broken.