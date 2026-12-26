---
title: Routing what needs no approval, over PostgreSQL
status: active
sourceFile: cmd/core/fiefrouter_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Author decisions D-240, D-243 and D-265 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-25
  recorded_at: '2026-12-25T23:58:02.000Z'
id: TEST-core-fief-router
type: test
---
An intent in each mode submitted through the router, one whose routing fails and is tried again after a growing pause, two past their expiry, one whose fief's scope expires while it awaits the owner, and eight replicas that route at once.