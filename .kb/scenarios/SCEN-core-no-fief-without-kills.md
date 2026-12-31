---
title: Given a core put together without the kills, when proposing is on, then it doesn't start
status: active
origin:
  kind: agent
  ref: Author decisions D-239, D-250, D-265 and D-270 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-30T10:55:25.327Z'
id: SCEN-core-no-fief-without-kills
type: scenario
---
Given a core with trading on, then proposing a fief, clearing a kill and killing are all served. Given one with trading off, then the first two are not. Given one put together with proposing and without the kills, then it doesn't start.

Amounts and instruments are synthetic.