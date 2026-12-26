---
title: The running image of a plugin's resource, from the watch and from the API server
status: active
sourceFile: internal/views/kube/plugins_test.go
verification_scope: unit
origin:
  kind: agent
  ref: D-307 of docs/DESIGN.md as of 2026-12-26, and the review of c3ea93fd4 of that day
  recorded_at: '2026-12-26T17:58:30.084Z'
id: TEST-views-kube-running-image
type: test
---
RecordOf over a resource whose spec asks for another image than the operator runs, and over one with no status; the plugins as the API server has them, before the watch starts and after.