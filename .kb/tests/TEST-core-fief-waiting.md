---
title: What waits on a fief and its worth over PostgreSQL
status: active
sourceFile: cmd/core/fiefwaiting_test.go
verification_scope: integration
origin:
  kind: agent
  ref: Coordinator session's brief to make the fief's page honest before agents trade, under author decisions D-246, D-278 and D-291 to D-294 in section 4 of docs/DESIGN.md, 2026-12-26
  recorded_at: '2026-12-26T06:02:27.381Z'
id: TEST-core-fief-waiting
type: test
---
Keeps fills, loses an order's call, holds a transaction, leaves an order without one, has the import change, lose and restore a booked transaction and holds up a kill, each over real rows, and reads the fief's page before and after the owner's answer; and values a fief by a close that gets too old.