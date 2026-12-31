---
title: An Agents toggle stored before agents ran is turned off once
status: active
origin:
  kind: agent
  ref: Author decisions D-212, D-256, D-261, D-300 and D-307 in section 4 of docs/DESIGN.md, with the coordinator session's brief on releasing the agents, 2026-12-31, and the author's answer of 2026-12-31 that the demo's played history may turn on the switch and the Ask box's toggle stays the owner's
  recorded_at: '2026-12-31T19:36:13.000Z'
id: SCEN-models-agents-toggle-off-once
type: scenario
---
Given a database in which an earlier core stored the Agents toggle as on, when the version from which agents run migrates it, then the toggle is off and every other one is as it was; and when the owner turns it on, then it stays on.