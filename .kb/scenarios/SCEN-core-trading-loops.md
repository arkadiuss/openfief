---
title: Given a core that serves with trading on, when it is told to stop, then it waits for what the gateway asked the broker
status: active
origin:
  kind: agent
  ref: Author decisions D-36, D-211, D-245 and D-248 in section 4 of docs/DESIGN.md, with the coordinator session's brief on running the order gateway, 2026-12-26
  recorded_at: '2026-12-26T02:49:16.000Z'
id: SCEN-core-trading-loops
type: scenario
---
Given a core that serves with trading on, then its gateway sends, cancels, books and compares without being asked. When the core is told to stop, then it takes no new work and ends once the gateway's calls have. Given a call that fails every second, then the log has it once in five minutes.