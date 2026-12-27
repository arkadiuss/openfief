---
title: The KillService over fakes
status: active
sourceFile: internal/views/connectapi/kills_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26
  recorded_at: '2026-12-26T18:23:03.272Z'
id: TEST-views-kill-service
type: test
---
Calls each method over fakes, without the owner's session, with scopes that are none and with each error, and checks the answers, the reasons and the log.