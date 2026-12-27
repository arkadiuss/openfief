---
title: Given a core whose trading is off, when the owner kills, then the fief is suspended and the open order is named, and stays open
status: active
origin:
  kind: agent
  ref: Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26
  recorded_at: '2026-12-26T18:23:52.702Z'
id: SCEN-execution-kill-trading-off
type: scenario
---
Given an active fief with an order open at the broker and a core whose trading is off, when the owner previews and signs a kill, then the preview says that the account has no connection, the fief is suspended, the kill stands finished and the order stays open. Given a kill cut short, when the core goes on with it, then it is finished.

Amounts and instruments are synthetic.