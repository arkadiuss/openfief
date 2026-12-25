---
title: Given an agent that keeps failing, can't be stopped or isn't told of something any more, then the owner is told, one item at a time
status: active
origin:
  kind: agent
  ref: Author decision D-260 in section 4 of docs/DESIGN.md, the design session's readings of it, and the coordinator session's brief for the attention items of agent trading, 2026-12-24
  recorded_at: '2026-12-24T22:30:35.257Z'
id: SCEN-attention-agent-wakes
type: scenario
---
Given an agent that fails three wakes in a row with one event, then one item says that it fails; given a wake that is done, then that item clears and another says that the agent isn't told of the event, until the owner resolves it. Given agents switched off while one runs that can't be stopped, then nothing is said for four minutes, and from the fifth one item is, until the wake has ended.