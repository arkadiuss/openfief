---
title: The core is down past the close
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the end of an agent's order without an end date, 2026-12-26
  recorded_at: '2026-12-26T02:08:57.702Z'
id: SCEN-execution-intent-session-close
type: scenario
---
Given a routed order without an end date whose session closes in six hours
When the core comes back three days later
Then the order isn't placed
And its money is free.