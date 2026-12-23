---
title: Given an instrument with no price from an open session, when an order is priced, then the last close up to five trading days old is its quote
status: active
origin:
  kind: agent
  ref: Proposal P-71 in docs/proposals/control-plane.md (commit 40fc4243), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T18:37:44.711Z'
id: SCEN-fiefs-latest-quote
type: scenario
---
Given a price of 100 PLN, when it is from the session now open, or is the last close outside a session or before its first trade, or is the last close during a session with no quote, and is up to five trading days old, then it prices a sale and a price band measures from it; when it is six trading days old, whichever it is, then it is no quote: a sale takes only a price the owner confirmed, the band denies an intent that is sent, and the owner's approval of one that waited isn't taken; a price from the open session that is a day old, a last close from the open session itself, a negative age and a quote that doesn't say what its price is are no quote either.

Amounts and instruments are synthetic, and the fee schedules are test fakes, no broker's fee table.