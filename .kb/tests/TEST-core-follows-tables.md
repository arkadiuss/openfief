---
title: A core reconciles SpiceDB after a change that may not have reached it, and now and then
status: active
sourceFile: cmd/core/authzwait_test.go
verification_scope: unit
origin:
  kind: agent
  ref: The security review's findings I-1 to I-4, 2026-12-25
  recorded_at: '2026-12-25T05:10:19.918Z'
id: TEST-core-follows-tables
type: test
---
With a reconcile and a sweep that are counted and answer what the test says: after a change that failed, one before the start's reconcile succeeded included, again until it succeeds and not after, every so often without a failure, at the next poll of a demo, also when the last one failed or found an empty ledger, and not after the core stops. The sweep runs before the reconcile for a marked change only; nothing is reconciled while it leaves a grant in the table, and a failure in SpiceDB alone keeps nothing back. A demo sweeps only after two looks that found the same accounts. Changes that keep coming put no repair off, and the last gets one of its own. Every read of the tables has a deadline. Failures in a row are logged once in that time with their number and without their text, and the success after them once.