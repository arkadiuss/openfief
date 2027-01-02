---
title: What a wake and its spans tell
status: active
sourceFile: internal/views/fiefwake_test.go
verification_scope: unit
origin:
  kind: agent
  ref: docs/DESIGN.md, D-297 and D-298 and D-320, with the coordinator session's brief on reading the agent's reviews, 2027-01-02
  recorded_at: '2027-01-02T02:30:27.000Z'
id: TEST-views-fief-wake
type: test
---
How a wake ended is read from its stored state, a wake that is not named gives a reader no field of it, and a span of time holds no more than its limit and says so.