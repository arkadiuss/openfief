---
title: Given a demo's visitor, when they open a fief, then they read its numbers and find nothing to press
status: active
origin:
  kind: agent
  ref: Author decisions D-297 and D-300 in docs/DESIGN.md, and the coordinator session's brief on who reads a fief, 2026-12-31
  recorded_at: '2026-12-31T20:28:04.169Z'
id: SCEN-ui-fief-reader-pages
type: scenario
---
Given a visitor without the thesis grant, when they open a fief, then the page has its budget, orders and history and says that the thesis isn't shared. Given the grant, then the page has the thesis. Given a visitor who may see no fief, then the list says that there is none and the accounts link to none. Given a proposed fief whose approval was voided, then the page says that it goes on once the owner approves it again, and not why.

Amounts and instruments are synthetic.