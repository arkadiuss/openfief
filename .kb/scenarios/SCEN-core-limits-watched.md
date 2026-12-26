---
title: Given a fief whose stored prices show it at its drawdown limit, when a minute has passed, then it is suspended
status: active
origin:
  kind: agent
  ref: Author decisions D-246, D-267 and D-272 in section 4 of docs/DESIGN.md, with the coordinator session's brief on checking the drawdown limit, 2026-12-26
  recorded_at: '2026-12-26T03:12:42.000Z'
id: SCEN-core-limits-watched
type: scenario
---
Given an active fief, when the prices stored show it at its drawdown limit, then it is suspended within a minute without anybody asking. Given a fief whose check fails, then every other one is checked all the same.