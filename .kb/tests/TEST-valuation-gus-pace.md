---
title: Requests to GUS stay under its limit
status: active
sourceFile: internal/valuation/gus/pace_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'The author''s answer of 2026-12-29 about the first real deployment: data that wasn''t ready yet should be shown as such; D-36 and D-94 in docs/DESIGN.md'
  recorded_at: '2026-12-29T22:31:59.000Z'
id: TEST-valuation-gus-pace
type: test
---
Asks for twelve years in a row over a clock that moves only when the client waits, then after a pause, then with a canceled wait.