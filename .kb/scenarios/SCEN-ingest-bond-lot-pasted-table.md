---
title: Given a copied table of the bonds held, when the owner checks it, then each row is a lot with its purchase date worked out
status: active
origin:
  kind: agent
  ref: Author decisions D-315 and D-98 in section 4 of docs/DESIGN.md, and the coordinator session's brief on the review of lot entry, 2026-12-31
  recorded_at: '2026-12-31T17:50:17.287Z'
id: SCEN-ingest-bond-lot-pasted-table
type: scenario
---
Given a row whose maturity date follows from one purchase date, then the lot has that date and says what it was worked out from. Given a maturity date that follows from two, then the line names both and needs a fix. Given an order that is not carried out, then it is skipped with its status, whatever numbers its row has. Given a number of bonds of 1.000, then the line needs a fix.

Amounts and instruments are synthetic.