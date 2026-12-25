---
title: Given events and wakes of long ago, when they are forgotten, then what the agent or the owner hasn't seen stays
status: active
origin:
  kind: agent
  ref: Author decisions D-211, D-212 and D-260 in section 4 of docs/DESIGN.md, with the coordinator session's answers on how long events and wakes are kept, 2026-12-25
  recorded_at: '2026-12-25T01:10:41.476Z'
id: SCEN-orchestration-keeping
type: scenario
---
Given an event whose wake ended 90 days ago, when a minute more has passed, then it is deleted, and its wake a year after its end. Given an event that was set aside, one that waits and one whose wake is still open, when years have passed, then they are there. Given settings that keep a wake shorter than its events, then they are refused.