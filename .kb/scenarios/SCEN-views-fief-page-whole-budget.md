---
title: Given a fief with holdings and open orders, when its owner opens it, then every part of its budget adds up to what the budget ledger holds
status: active
origin:
  kind: agent
  ref: Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24
  recorded_at: '2026-12-24T19:42:27.033Z'
id: SCEN-views-fief-page-whole-budget
type: scenario
---
Given a fief that holds units and has an open order, when it is read, then the reserved part, the cost, the exit reserve, the shortfall, the total and what is left are the ledger's own, each part in percent of the lease rounded to two places. Given nothing that values the fief, then it has no value, peak or fall. Given a thesis whose approved version isn't recorded, then the latest is shown and the approved one is named unknown.

Amounts and instruments are synthetic.