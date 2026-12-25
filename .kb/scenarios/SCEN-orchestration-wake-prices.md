---
title: Given a scheduled wake that is due, when the day's prices are late, then it waits for them up to a limit and then starts without them
status: active
origin:
  kind: agent
  ref: The design session's readings of author decisions D-212 and D-260 in section 4 of docs/DESIGN.md, not the author's words, passed on by the coordinator session, 2026-12-24
  recorded_at: '2026-12-24T21:17:39.871Z'
id: SCEN-orchestration-wake-prices
type: scenario
---
Given prices half an hour after the close, then the wake starts with them. Given none two hours after it, the limit, then the wake starts and the agent is told that they are missing, also when their source is down. Given a fill meanwhile, then it wakes the agent at once.