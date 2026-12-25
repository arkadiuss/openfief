---
title: Given no fief, when the owner opens the accounts, then nothing mentions fiefs, and once there is one the page links to them
status: active
origin:
  kind: agent
  ref: Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24
  recorded_at: '2026-12-24T19:42:32.917Z'
id: SCEN-ui-fiefs-under-accounts
type: scenario
---
Given a core without a fief, when the owner opens the accounts, then there is no link, and the fiefs' page says there are none. Given a fief, then the accounts link to the fiefs, whose page marks Accounts in a navigation of four places. Given a core that can't say, then the link stays, and given one older than fiefs, then it doesn't.

Amounts and instruments are synthetic.