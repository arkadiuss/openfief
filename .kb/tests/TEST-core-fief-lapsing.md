---
title: An approved fief lapses
status: active
sourceFile: cmd/core/fieflapsing_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief on the end of an approved fief, 2026-12-25
  recorded_at: '2026-12-25T16:35:05.616Z'
id: TEST-core-fief-lapsing
type: test
---
On PostgreSQL: a fief that isn't active seven days after its approval can't be activated and is closed once, also with several replicas and a damaged fief beside it, a new approval starts the days anew, and none is closed earlier.