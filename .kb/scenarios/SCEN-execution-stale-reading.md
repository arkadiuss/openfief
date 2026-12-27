---
title: Given the owner changed the thesis, when an agent names the version before, then its intent is taken
status: active
origin:
  kind: agent
  ref: Author decisions D-212 and D-301 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T03:24:20.000Z'
id: SCEN-execution-stale-reading
type: scenario
---
Given a fief whose thesis got a second version, when its agent sends an intent under the first or the second, then it is judged. When it names a third or none, then it is refused and nothing of it is stored.