---
title: Given an entered lot of 40 bonds, when the owner enters 10 bonds of that series and day, then nothing changes until they confirm it
status: active
origin:
  kind: agent
  ref: Author decisions D-315 and D-98 in section 4 of docs/DESIGN.md, and the coordinator session's brief on the review of lot entry, 2026-12-31
  recorded_at: '2026-12-31T17:50:13.780Z'
id: SCEN-ingest-bond-lot-replace-confirmed
type: scenario
---
Given an entered lot, when another number of bonds comes for its series and day, then it is refused with both numbers and with what it would replace named. When the owner confirms that, then the lot has a new version. Given that they confirmed another lot, or that the entered one changed since, then it is refused again. Given two entries of one series and day at the same time, then one is booked and the other refused. Given the same number at the same price, then it passes and nothing changes.

Amounts and instruments are synthetic.