---
title: A connector that dies while loading shows as a gap
status: active
origin:
  kind: agent
  ref: The review of 2026-12-30 of the change for the author's first real deployment; D-94 and D-130 in docs/DESIGN.md
  recorded_at: '2026-12-30T00:40:53.000Z'
id: SCEN-valuation-loading-item-ends
type: scenario
---
Given an acknowledged item that says market data is still loading, when the connector's third sync in a row fails, then after the next attention check and the revaluation it asks for, the same item is open and says that market data stopped arriving.