---
title: The history on any day the demo is loaded
status: active
origin:
  kind: agent
  ref: Author decisions D-300 and D-305 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T11:38:34.000Z'
id: SCEN-demo-history-script
type: scenario
---
Given the demo's prices for the year before the day it is loaded, when the script is played, then the fief is opened, its agent trades and is refused, the owner trades directly, the fief is suspended at its drawdown limit and approved again, the agent is killed, the kill cleared and the fief approved again and raised to autotrade. When the fief was suspended for anything else, then the script stops with an error.