---
title: Given a short-term and a long-term thesis, when trading days close, then the agent wakes after each and once a week
status: active
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24
  recorded_at: '2026-12-24T15:44:53.235Z'
id: SCEN-orchestration-wake-schedule
type: scenario
---
Given a fief of a short-term thesis that is active since a Monday morning, when the market closes on Monday and Tuesday and is shut on Wednesday, then its agent wakes after each of the two closes and not on Wednesday. Given the core was down for three closes, when it is back, then the agent wakes once. Given a long-term thesis, when a week passes, then the agent wakes once, on the weekday it began or at the next close.