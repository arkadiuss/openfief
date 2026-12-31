---
title: Given an entered lot of 40 bonds, when the owner enters 10 bonds of that series and day, then nothing changes until they confirm it
status: active
origin:
  kind: agent
  ref: Author decisions D-315 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T13:36:30.524Z'
id: SCEN-ingest-bond-lot-replace-confirmed
type: scenario
---
Given an entered lot, when another number of bonds comes for its series and day, then it is refused with both numbers. When the owner confirms, then the lot has a new version. Given the same number at the same price, then it passes and nothing changes.

Amounts and instruments are synthetic.