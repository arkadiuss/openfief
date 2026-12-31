---
title: Given a list with one wrong line, when the owner checks it, then that line is named with its reason and nothing can be confirmed
status: active
origin:
  kind: agent
  ref: Author decisions D-315 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T13:35:57.706Z'
id: SCEN-ui-bond-lot-list
type: scenario
---
Given a list without a mistake, when the owner checks it, then a table shows it and nothing is booked until they confirm. Given a list with a wrong line, then the page names the line and offers only to correct the list. Given a line that changes a lot, then the table says both numbers of bonds and the button says that it changes a lot.

Amounts and instruments are synthetic.