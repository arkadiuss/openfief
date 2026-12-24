---
title: Given a fief held back by a kept fill, when the owner says that it isn't the fief's, then its orders can be settled and the fill stays a record
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T14:45:05.397Z'
id: SCEN-execution-kept-fill-answered
type: scenario
---
Given a suspended fief whose order can't be settled over a kept fill, when the owner says with their session that the fill isn't the fief's, then the order is settled, the fief stays suspended, and the fill is still there as it was reported, with the answer; without the owner's session, for another fief or for a fill nobody kept, nothing changes.