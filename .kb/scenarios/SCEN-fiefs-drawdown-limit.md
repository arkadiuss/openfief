---
title: Given a fief with a 20% drawdown limit and a 1,000 PLN peak, when its value is checked, then a value at or below 800 PLN suspends it and asks for an attention item offering a sell-all
status: active
origin:
  kind: agent
  ref: Author decisions D-235 to D-249 in section 4 of docs/DESIGN.md (branch ccr-10de05b3-q4kiz2), with the coordinator session's rulings on manual mode (P-70 not decided) and price bands (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-23T08:49:08.194Z'
id: SCEN-fiefs-drawdown-limit
type: scenario
---
Given an active fief with a 20% drawdown limit, when its value is 800.01 PLN against a 1,000 PLN peak, then nothing changes; at 800 PLN or at 0 PLN it is suspended for the drawdown limit and the check asks for an attention item offering a sell-all, and its budget is unchanged; a fief already suspended by a kill stays so with no attention item; a check with no peak, a negative value, a peak in USD or of a fief not yet approved is refused.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.