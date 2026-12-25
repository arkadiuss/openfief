---
title: Given an agent whose wakes fail, when three failed in a row, then its fief is named with when that began
status: active
origin:
  kind: agent
  ref: The design session's readings of author decisions D-212 and D-260 in section 4 of docs/DESIGN.md, not the author's words, passed on by the coordinator session, 2026-12-24
  recorded_at: '2026-12-24T21:17:40.873Z'
id: SCEN-orchestration-failing
type: scenario
---
Given two failures and a skipped wake, then nothing is named. Given a third failure, then the fief is named since the first, and the same after a fourth. Given a wake that is done, or a fief that is over, then it isn't.