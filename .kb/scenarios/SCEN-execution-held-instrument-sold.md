---
title: A listing is renamed while a fief holds it
status: active
origin:
  kind: agent
  ref: Coordinator session's findings from the review of the order gateway's audit and bounds, 2026-12-25
  recorded_at: '2026-12-25T17:00:28.220Z'
id: SCEN-execution-held-instrument-sold
type: scenario
---
Given a fief that holds an instrument
And market data that knows it by another symbol since
When the agent's intent to sell names it as it was bought
Then the name is accepted.