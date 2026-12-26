---
title: Given an intent that awaits the owner, when its fief's scope expires, then it is ended within seconds
status: active
origin:
  kind: agent
  ref: Author decisions D-240, D-248 and D-265 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the intents' driver, 2026-12-26
  recorded_at: '2026-12-26T03:25:05.000Z'
id: SCEN-core-intents-driven
type: scenario
---
Given an intent that awaits the owner, when its fief's scope expires, then a round ends it. Given an intent that a stopped core left reserved, then a round routes it.