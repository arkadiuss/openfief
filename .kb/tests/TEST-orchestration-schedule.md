---
title: Table tests of the wake schedule
status: active
sourceFile: internal/orchestration/schedule_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24
  recorded_at: '2026-12-24T15:44:52.762Z'
id: TEST-orchestration-schedule
type: test
---
The default by horizon, the last and the next time due over synthetic trading calendars with closed days and weekends, calendars that don't cover the time, and the owner's day across a clock change.