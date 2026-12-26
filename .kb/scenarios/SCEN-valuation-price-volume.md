---
title: Given stored prices with a volume, with zero and without one, when they are read, then each has what it was stored with
status: active
origin:
  kind: agent
  ref: Author decisions D-94, D-161, D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24
  recorded_at: '2026-12-24T18:26:45.314Z'
id: SCEN-valuation-price-volume
type: scenario
---
Given stored prices with a volume, with zero and without one, when they are read, then each has what it was stored with, and storing them again changes nothing. Given a price stored with a volume, when it comes again without one, then it has none. Given two sources of one instrument, when a range of days is read, then only the instrument's own source answers.

Amounts and instruments are synthetic.