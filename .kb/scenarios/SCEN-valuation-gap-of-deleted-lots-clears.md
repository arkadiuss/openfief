---
title: The gap item of deleted lots is cleared
status: active
origin:
  kind: agent
  ref: The review of 2026-12-30 of the change for the author's first real deployment; D-94 and D-130 in docs/DESIGN.md
  recorded_at: '2026-12-30T00:40:53.000Z'
id: SCEN-valuation-gap-of-deleted-lots-clears
type: scenario
---
Given an account with a standing market-data-gap item about CPI, when its only bond lots are deleted and the account stays, then the revaluation clears the item, and no other account's.