---
title: Given a signed kill whose row the database refuses, when it runs, then the orders are cancelled and it is told as not standing
status: active
origin:
  kind: agent
  ref: Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26
  recorded_at: '2026-12-26T18:23:38.432Z'
id: SCEN-views-owner-kills
type: scenario
---
Given an active fief with an open order and a proposed one, when the owner previews a kill of their agent, then both are named, with the order. Given the signature, when it is handed in, then the fief is suspended, the order cancelled and the kill stands. Given a database that refuses the kill's row, or that is gone, then the order is cancelled all the same and the kill is told as not standing, and killing again needs another signature. Given a scope of no kind, then it is refused.

Amounts and instruments are synthetic.