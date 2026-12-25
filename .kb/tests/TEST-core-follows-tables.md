---
title: A core reconciles SpiceDB after a change that may not have reached it, and now and then
status: active
sourceFile: cmd/core/authzwait_test.go
verification_scope: unit
origin:
  kind: agent
  ref: The security review's findings G-2 to G-5 and the race of placements, 2026-12-25
  recorded_at: '2026-12-25T02:53:12.382Z'
id: TEST-core-follows-tables
type: test
---
With a reconcile that is counted and answers what the test says: after a change that failed, again until it succeeds and not after, never before the start's own succeeded, every so often without a failure, at the next poll of a demo, and not after the core stops. Failures in a row are logged once in that time with their number and without their text, and the success after them once.