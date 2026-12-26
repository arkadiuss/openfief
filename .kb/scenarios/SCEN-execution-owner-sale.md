---
title: Given a stopped fief with holdings, when the owner confirms a sale, then what has a price is sold once
status: active
origin:
  kind: agent
  ref: Author decisions D-245, D-246, D-266, D-271, D-276 and D-282 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-25
  recorded_at: '2026-12-25T07:04:42.000Z'
id: SCEN-execution-owner-sale
type: scenario
---
Given a suspended fief that holds two instruments, one with no quote, when the owner confirms the sale, then the other is sold at three percent below its quote and routed, and the first is shown to price. Given the same approval again, then nothing changes. Given a price the owner confirmed for the first, on another approval, then it is sold at that price. Given an account without a trading connection, then the sales await the owner.