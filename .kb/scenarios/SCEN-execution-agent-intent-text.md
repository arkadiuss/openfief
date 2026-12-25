---
title: An agent sends an intent whose ID is a message
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway's settings and the bounds on what an agent and a broker name, 2026-12-25
  recorded_at: '2026-12-25T14:13:25.944Z'
id: SCEN-execution-agent-intent-text
type: scenario
---
Given an active fief
When its agent sends an intent whose ID has a line break, an instruction and a link
Then the intent is refused for its ID
And nothing is stored.