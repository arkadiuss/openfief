---
title: Given intents being reserved, when the fief is killed or its mode lowered at the same time, then none keeps its old authority
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T18:06:28.797Z'
id: SCEN-execution-stop-releases-intents
type: scenario
---
Given a fief in autotrade mode with 30 intents being submitted, when it is killed or its mode is lowered at the same time, then every intent stored is released, or awaits the owner in approve_each mode, and a killed fief holds no reservation; a fill that breaches releases what waits. Given a fief with one order working at the broker and one on its way, when its totals, lots, reservation, history, or the first order's intent, decision, quantity or fills are damaged and it is killed, then the kill names both orders whether or not it could suspend the fief; when the order's broker ID is gone it is named as not listed, and when no order can be read the whole fief is.

Amounts and instruments are synthetic.