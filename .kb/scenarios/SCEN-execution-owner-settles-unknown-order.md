---
title: Given an order the broker forgot, when the owner settles it, then it ends at what is booked
status: active
origin:
  kind: agent
  ref: The coordinator session's brief to fix what an independent review of the order gateway found, under author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, 2026-12-23
  recorded_at: '2026-12-23T23:35:08.011Z'
id: SCEN-execution-owner-settles-unknown-order
type: scenario
---
Given an order whose placing was never answered, or whose end was never told, and that the broker has forgotten, when the owner settles it in their session, then it ends at what is booked and the rest of its reservation is released; without the owner's session, or while the order may be open, nothing changes.