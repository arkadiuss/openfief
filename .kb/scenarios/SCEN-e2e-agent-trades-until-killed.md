---
title: An agent in a pod of its own trades within its lease until the owner kills it
status: active
origin:
  kind: agent
  ref: Author decisions D-12, D-233, D-240, D-275 and D-307 in section 4 of docs/DESIGN.md, with the coordinator session's brief on an agent's pod in the end-to-end suite, 2026-12-31
  recorded_at: '2026-12-31T12:40:00.000Z'
id: SCEN-e2e-agent-trades-until-killed
type: scenario
---
Given the demo installed with its history played, and the scripted agent installed by the owner under a name of its own, when the owner proposes a fief for it and approves it with their passkey, then the core wakes the agent, the orders the lease has room for are sent to the simulated broker and the others are denied, and on a trading day what fills is booked to the fief; and when the owner kills the agent with their passkey, then the fief is suspended with no order open, an order sent with the agent's own token is refused, and the agent isn't woken again.