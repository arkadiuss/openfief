---
title: Thesis grants end with what they name, and SpiceDB is kept in step
status: active
sourceFile: cmd/core/thesisaccess_test.go
verification_scope: integration
origin:
  kind: agent
  ref: The coordinator session's brief on wiring the thesis grants, 2026-12-24
  recorded_at: '2026-12-25T15:38:02.849Z'
id: TEST-core-thesis-grants-end
type: test
---
Under task test:pg, over the real store and an in-memory SpiceDB: a deleted account, sleeve and plugin end theirs at once, and what a revocation or an uninstall missed ends with the next sweep, which runs at start and for a change that may not have reached SpiceDB, never because time passed; the sweeps of both kinds of grant run whatever becomes of the other; missing and left-over relationships are repaired and no other touched; SpiceDB down, its model not written and its key missing are errors; and a sleeve deleted through the core's own wiring.