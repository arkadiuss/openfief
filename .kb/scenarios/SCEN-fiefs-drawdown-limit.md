---
title: Given a fief with a 20% drawdown limit and a 1,000 PLN peak, when its value is checked, then a value at or below 800 PLN suspends it and asks for an attention item offering a sell-all
status: active
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:15.856Z'
id: SCEN-fiefs-drawdown-limit
type: scenario
---
Given an active fief with a 20% drawdown limit, when its value is 800.01 PLN against a 1,000 PLN peak, then nothing changes; at 800 PLN or at 0 PLN it is suspended for the drawdown limit and the check asks for an attention item offering a sell-all, and its budget is unchanged; with a limit of 100% it stays active at 0.01 PLN and is suspended at 0 PLN; a fief already suspended by a kill stays so with no attention item; a check with no peak, a negative value, a peak in USD or of a fief not yet approved is refused.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.