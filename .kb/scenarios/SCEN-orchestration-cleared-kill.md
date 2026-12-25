---
title: Given a kill that was cleared before anybody looked, when the agent makes a call, then it is refused
status: active
origin:
  kind: agent
  ref: Author decisions D-211, D-212 and D-260 in section 4 of docs/DESIGN.md, with the coordinator session's answers on how long events and wakes are kept, 2026-12-25
  recorded_at: '2026-12-25T01:27:16.257Z'
id: SCEN-orchestration-cleared-kill
type: scenario
---
Given an agent that runs, when a kill is raised and cleared before the next look, then its next call is refused and the wake is stopped for the kill. Given a kill cleared before the agent started, then its wake goes on. Given a fief that is revoked while its agent runs, then its calls are refused and it is stopped. Given a wake that was to be stopped, when its agent ends it first, then it ends for what it was to be stopped for.