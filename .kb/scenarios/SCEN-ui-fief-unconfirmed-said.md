---
title: Given an order the owner settled on their word, when they open the fief, then the page doesn't call it booked
status: active
origin:
  kind: agent
  ref: Coordinator session's brief to make the fief's page honest before agents trade, under author decisions D-246, D-278 and D-291 to D-294 in section 4 of docs/DESIGN.md, 2026-12-26
  recorded_at: '2026-12-26T04:58:54.480Z'
id: SCEN-ui-fief-unconfirmed-said
type: scenario
---
Given an order whose placing was never answered, then its page says Unaccounted for, and Settled by you once the owner has settled it. Given an order placed by hand that the owner cancelled, then it says Cancelled by you. Given a fief in manual mode, then the page says that its account isn't compared with a broker.

Amounts and instruments are synthetic.