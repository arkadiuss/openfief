---
title: A flood of direct trades or reports is a few items a day
status: active
sourceFile: internal/attention/app/tradingdays_test.go
verification_scope: unit
origin:
  kind: agent
  ref: Author decision D-281 in section 4 of docs/DESIGN.md, with the coordinator session's review finding on the shared item of direct trades, 2026-12-25
  recorded_at: '2026-12-26T00:31:39.000Z'
id: TEST-attention-app-tradingdays
type: test
---
Ten of an account's day have an item each, and one more counts the rest and names the symbols that came last: a new one each time up to ten, and how many more there are.