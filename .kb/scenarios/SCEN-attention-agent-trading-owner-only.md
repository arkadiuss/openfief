---
title: Given items of agent trading, when a viewer, a script token, a plugin, a demo session and the owner list them, then only the owner sees and counts them
status: active
origin:
  kind: agent
  ref: Author decisions D-130, D-196, D-239, D-247, D-275, D-279, D-281, D-286, D-292 and D-294 in section 4 of docs/DESIGN.md, with the coordinator session's brief for the attention items of agent trading, 2026-12-24
  recorded_at: '2026-12-24T20:03:51.633Z'
id: SCEN-attention-agent-trading-owner-only
type: scenario
---
Given one item of each kind, when each kind of caller lists the attention items, then the owner gets all of them and everybody else none, nor a count of them. Given any cause and names as long as they may be, then the detail names no amount.