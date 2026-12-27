---
title: Given a revoked fief with an open order, when the order is done, then the next round hands its holdings to the owner
status: active
origin:
  kind: agent
  ref: Author decisions D-239 and D-250 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-27T08:39:00.805Z'
id: SCEN-core-fief-hand-over
type: scenario
---
Given two revoked fiefs that hold units, one with an order still open, when the core makes a round, then the holdings of the other are the owner's and the first keeps its own. Given that order is done and settled, when the core makes another round, then the first is handed over too, and a further round changes nothing.

Amounts and instruments are synthetic.