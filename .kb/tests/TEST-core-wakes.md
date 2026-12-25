---
title: Wakes over PostgreSQL and the job queue, with real fiefs and kills and a scripted runner
status: active
sourceFile: cmd/core/wakes_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24
  recorded_at: '2026-12-24T15:44:53.128Z'
id: TEST-core-wakes
type: test
---
Scheduled wakes and missed ones, events delivered again, during a wake and over the cap, each thing that keeps an agent asleep, a kill between a wake's record and its start, replicas at once and overlapping, a crash mid-wake, a lost job, each way a wake ends, the owner's settings, and one event's wake through a working River client.