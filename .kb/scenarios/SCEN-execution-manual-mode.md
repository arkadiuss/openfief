---
title: Given a manual fief's intent, when it is reserved, then it awaits the owner, is placed by hand and its order, handed in, books its fill
status: active
origin:
  kind: agent
  ref: Author decisions D-235 to D-249 in section 4 of docs/DESIGN.md (branch ccr-10de05b3-q4kiz2), with the coordinator session's rulings on manual mode (P-70 not decided) and price bands (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-23T08:49:09.621Z'
id: SCEN-execution-manual-mode
type: scenario
---
Given a manual fief with a 5,000 PLN lease and an intent to buy 10 units at a 100 PLN limit, when it is reserved, then it awaits the owner; marked placed by hand, it is routed; its order handed in with the intent's quantity and limit starts working, and one with another quantity or no ID is refused; a fill of 10 units at 99 PLN with a 1 PLN fee is booked to the fief, whose usage is then 990 PLN at cost. No imported transaction is matched. In draft_only no intent is submitted; in approve_each and autotrade a manual placement is refused.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.