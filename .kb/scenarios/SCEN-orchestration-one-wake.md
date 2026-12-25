---
title: Given six replicas at once and a crash mid-wake, when they wake one fief's agent, then never two wakes run and the fief isn't stuck
status: active
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24
  recorded_at: '2026-12-24T15:44:54.002Z'
id: SCEN-orchestration-one-wake
type: scenario
---
Given six replicas that look at one fief while 30 events arrive, then its wakes run one at a time and each event is told once. Given a core that crashed while an agent ran, when its time is over, then another replica stops the agent, ends the wake as timed out and the next wake takes its events; while the agent can't be stopped, no other wake starts. Given the job of a recorded wake is lost, then the wake is asked for again and runs. Given an agent that can't be stopped, when the fief is looked at, then only the stop's own job waits for it, and it is asked for again. Given a core paused past the time a wake may start in, then it doesn't start the wake.