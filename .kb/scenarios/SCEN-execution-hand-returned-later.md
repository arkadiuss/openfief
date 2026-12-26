---
title: A lost transaction comes back with the next day's date
status: active
origin:
  kind: agent
  ref: Coordinator session's review of the orders placed by hand, 2026-12-26
  recorded_at: '2026-12-26T02:25:26.836Z'
id: SCEN-execution-hand-returned-later
type: scenario
---
Given two like orders placed by hand and one transaction that filled the first
When the import loses it and brings one like it dated a day later, or in two parts
Then the second order stays unfilled and the owner is asked.