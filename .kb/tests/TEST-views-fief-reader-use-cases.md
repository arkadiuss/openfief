---
title: Test what a reader of a fief is given
status: active
sourceFile: internal/views/app/fiefview/readers_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decisions D-297 and D-300 in docs/DESIGN.md, and the coordinator session's brief on who reads a fief, 2026-12-31
  recorded_at: '2026-12-31T20:27:49.132Z'
id: TEST-views-fief-reader-use-cases
type: test
---
Table tests over the owner, viewers with and without each grant and demo sessions: the list at every page size, each fief's calls, a proposed fief, a fief that is hidden, one that isn't there, a grant that ends between two pages, and an authorizer that doesn't answer.