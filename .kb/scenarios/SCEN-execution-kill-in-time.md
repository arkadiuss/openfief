---
title: Given every database connection taken and one fief locked, when the owner kills everything, then every open order's cancel is sent within five seconds
status: active
origin:
  kind: agent
  ref: Author decisions D-233, D-248 and D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on kills with a full pool, 2026-12-26
  recorded_at: '2026-12-27T00:17:43.672Z'
id: SCEN-execution-kill-in-time
type: scenario
---
Given five active fiefs with three open orders and one unsent each, one of them locked, and every connection of the core's pool taken, when the owner kills everything, then all fifteen cancels are sent within five seconds, and once the connections are free the locked fief is suspended and no unsent order is placed. Given an order that reaches the broker just after the kill read its open orders, then the next sweep cancels it. Given the row of the passkey that signed is held, then the kill goes on after a second.

Amounts and instruments are synthetic.