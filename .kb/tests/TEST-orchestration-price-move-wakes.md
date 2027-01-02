---
title: Moves of a fief's instruments wake its agent once
status: active
sourceFile: cmd/core/wakes_pricemove_test.go
verification_scope: integration
origin:
  kind: agent
  ref: docs/DESIGN.md, D-304, D-260 and D-112, with the coordinator session's brief on the owner's wake settings, 2027-01-02
  recorded_at: '2027-01-02T06:57:54.000Z'
id: TEST-orchestration-price-move-wakes
type: test
---
On a disposable PostgreSQL, two instruments of a fief's list move on one day and one wake tells of both, once; nothing wakes without a percentage, for a close stored when it was set, or of a suspended fief; the list is read from the fief's rules and a disputed close is told as one.