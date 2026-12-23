---
title: Given intents being reserved, when the fief is killed or its mode lowered at the same time, then none keeps its old authority
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T11:55:49.073Z'
id: SCEN-execution-stop-releases-intents
type: scenario
---
Given a fief in autotrade mode with 30 intents being submitted, when it is killed or its mode is lowered at the same time, then every intent stored is released, or awaits the owner in approve_each mode, and a killed fief holds no reservation; a kill also names the intents whose orders are still working, and a fill that breaches releases what waits.

Amounts and instruments are synthetic.