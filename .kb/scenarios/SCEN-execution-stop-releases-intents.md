---
title: Given intents being reserved, when the fief is killed or its mode lowered at the same time, then none keeps its old authority
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23
  recorded_at: '2026-12-23T23:32:30.687Z'
id: SCEN-execution-stop-releases-intents
type: scenario
---
Given a fief in autotrade mode with 30 intents being submitted, when it is killed or its mode is lowered at the same time, then every intent stored is released, or awaits the owner in approve_each mode, and a killed fief holds no reservation; a fill that breaches releases what waits. Given a fief with one order working at the broker and one on its way, when its totals, lots, reservation, history, or the first order's intent, decision, quantity or fills are damaged and it is killed, then the kill names both orders and suspends the fief; when the order's broker ID is gone it is named as not listed, and when no order can be read the whole fief is. Given two waiting intents, one that can't be read or whose reservation is gone, when the fief is killed, suspended or revoked, its drawdown limit narrowed past its fall or a fill breaches, then the fief stops, the sound one is released and the other told, and it is released once repaired.

Amounts and instruments are synthetic.