---
title: An item about data still loading stays one item
status: active
sourceFile: internal/attention/rules_test.go
verification_scope: unit
origin:
  kind: agent
  ref: 'The author''s report of 2026-12-29 on the first real deployment: the Inbox said that market data stopped arriving while the treasury-bonds instance was still catching up; D-94 and D-130 in docs/DESIGN.md'
  recorded_at: '2026-12-29T22:18:15.000Z'
id: TEST-attention-rules-loading
type: test
---
Observes one item through loading, acknowledged, cleared and no longer loading, with fixed times.