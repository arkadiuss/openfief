---
title: Given an intent, when its reference is made again after a crash, then it is the same and matches its fief
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23
  recorded_at: '2026-12-23T20:46:26.438Z'
id: SCEN-execution-order-named-by-client-reference
type: scenario
---
Given an intent of a fief, when its client reference is made twice, then both are equal; it matches its own agent, sleeve and fief and no other's; it contains none of their IDs; and a reference the owner gave an order isn't taken for one of ours.