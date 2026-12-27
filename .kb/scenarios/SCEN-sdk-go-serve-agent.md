---
title: Given an agent served by the SDK, when its wake is over, then nothing of it runs any more
status: active
origin:
  kind: agent
  ref: Author decisions D-206, D-240, D-253, D-260 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the agent contract, 2026-12-26
  recorded_at: '2026-12-26T18:01:34.000Z'
id: SCEN-sdk-go-serve-agent
type: scenario
---
Given an agent that works on a wake, when the core stops the wake, then the stop is answered once the agent's function has returned. Given the core stops the wake, the wake's time is up or its stream breaks, when the agent's function hasn't returned in time, then the process ends. Given the core doesn't let the agent read a wake, then the agent's function never runs. Given a wake runs, when another one comes, then it is refused. Given the agent's function fails, then the core and the log get none of its text.