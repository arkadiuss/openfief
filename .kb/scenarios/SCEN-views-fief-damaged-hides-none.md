---
title: Given a fief whose rows are damaged, when the owner lists the fiefs, then it is there as unreadable, and so are all others whole
status: active
origin:
  kind: agent
  ref: Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24
  recorded_at: '2026-12-24T19:42:28.889Z'
id: SCEN-views-fief-damaged-hides-none
type: scenario
---
Given three fiefs of which one has a damaged row, when they are listed, then the damaged one says it can't be read and the others are complete. Given an order or a decision that is damaged, then the same holds among its fellows. Given a page part the core fails to give, then that part says so and never that there is nothing.

Amounts and instruments are synthetic.