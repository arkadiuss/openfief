---
title: Given a database without the demo's marker, when the gateway asks the simulated broker, then it gets no answer until the marker is there
status: active
origin:
  kind: agent
  ref: Author decisions D-68, D-212, D-248, D-250, D-263 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-26
  recorded_at: '2026-12-26T01:07:28.000Z'
id: SCEN-core-simulated-connection
type: scenario
---
Given a database that no demo was loaded into, when the gateway asks the simulated broker, then it fails. Given the demo is loaded afterwards, then the next question is answered without a restart.