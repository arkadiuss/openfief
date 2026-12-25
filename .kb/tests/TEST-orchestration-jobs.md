---
title: Tests of the orchestration jobs' set-up
status: active
sourceFile: internal/orchestration/jobs/jobs_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24
  recorded_at: '2026-12-24T15:44:53.035Z'
id: TEST-orchestration-jobs
type: test
---
Registering without what the jobs need, or twice, is refused, and a job asked for outside a transaction is refused.