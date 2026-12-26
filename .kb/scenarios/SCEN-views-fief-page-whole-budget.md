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
Given a fief that holds units and has an open order, when it is read, then the reserved part, the cost, the exit reserve, the shortfall, the total and what is left are the ledger's own, each part in percent of the lease rounded to two places. Given nothing that values the fief, then it has no value, peak or fall. What it shows of its thesis is in SCEN-views-fief-thesis-now. Given a thesis with a version newer than the one the owner approved, then the approved one's text is shown and the newer one is named. Given a fief that keeps no approved version, then the latest is shown and said not to be approved. Given an approved version whose text no longer has the hash the owner signed, then no text is shown.

Amounts and instruments are synthetic.