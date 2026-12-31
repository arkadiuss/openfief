---
title: Given a bond account, when the owner adds a lot and enters another, then the form keeps the date and the new lot is marked as being valued
status: active
origin:
  kind: agent
  ref: Author decisions D-315 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T13:35:41.906Z'
id: SCEN-ui-bond-lots-in-a-row
type: scenario
---
Given a bond account, when the owner adds a lot to enter another, then the form is empty but for the purchase date and the notice names the lot. When they finish, then the notice stands over the open lots. Given an address that names a lot the account lacks, then nothing says it was added. Given a viewer, then the row says that the lot is being valued and no form shows. Given a series that lacks an index reading, then the page names it, and the time of the sync only while one is planned and none fails.

Amounts and instruments are synthetic.