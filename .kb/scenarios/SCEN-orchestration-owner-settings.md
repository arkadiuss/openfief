---
title: Given an active fief, when the owner sets another schedule and cap in their session, then they hold from then on and are audited
status: active
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24
  recorded_at: '2026-12-24T15:44:54.182Z'
id: SCEN-orchestration-owner-settings
type: scenario
---
Given a weekly fief, when the owner sets every trading day after Thursday's close, then nobody is woken for Thursday and the agent wakes after Friday's close. Given someone without an owner session, an unknown fief or an audit log that takes nothing, when they set it, then it is refused and nothing is stored. Given a cap of zero, when a fill arrives, then it wakes nobody. Given a scheduled wake that is due while another one runs, when the owner changes the schedule twice, then it starts once the other ended. Given the schedule there is already, when the owner sets it again, then nothing changes and nothing is audited.