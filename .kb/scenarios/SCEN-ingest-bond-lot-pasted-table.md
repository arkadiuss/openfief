---
title: Given a copied table of the bonds held, when the owner checks it, then each row is a lot with its purchase date worked out
status: active
origin:
  kind: agent
  ref: Author decisions D-315 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T13:36:49.327Z'
id: SCEN-ingest-bond-lot-pasted-table
type: scenario
---
Given a row whose maturity date follows from one purchase date, then the lot has that date and says what it was worked out from. Given a maturity date that follows from two, then the line names both and needs a fix. Given an order that is not carried out, then it is skipped with its status.

Amounts and instruments are synthetic.