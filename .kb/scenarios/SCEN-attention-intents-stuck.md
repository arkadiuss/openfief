---
title: Given an agent's intent that waits, when its fief's rules can't be read for 15 minutes, then the owner has an item for the fief
status: active
origin:
  kind: agent
  ref: Author decisions D-240, D-248 and D-265 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the intents' driver, 2026-12-26
  recorded_at: '2026-12-26T03:25:05.000Z'
id: SCEN-attention-intents-stuck
type: scenario
---
Given an agent's intent that waits, when its fief's rules can't be read for 15 minutes, then the owner has one item for the fief, which gives no number. Given the rules are read again or no intent waits, then it closes. Given the owner's own sale, then it raises none.