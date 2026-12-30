---
title: Which accounts are revalued because their source stopped loading
status: active
sourceFile: internal/valuation/app/loadinggaps_test.go
verification_scope: unit
origin:
  kind: agent
  ref: The review of 2026-12-30 of the change for the author's first real deployment; D-94 and D-130 in docs/DESIGN.md
  recorded_at: '2026-12-30T00:10:24.000Z'
id: TEST-valuation-app-loading-gaps
type: test
---
Runs the check over fakes with one item: its source loads or not, the account's revaluation is pending or running, the series has no source, or the item doesn't say that data is loading.