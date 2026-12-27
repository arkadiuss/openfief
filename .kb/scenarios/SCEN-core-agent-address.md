---
title: Given an agent's plugin in the cluster, when the core calls it, then it finds its Service
status: active
origin:
  kind: agent
  ref: Author decisions D-59, D-253, D-260 and D-275 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26
  recorded_at: '2026-12-27T05:05:09.000Z'
id: SCEN-core-agent-address
type: scenario
---
Given an installed plugin, when the core looks for it, then it gets the address of its Service. When the Service isn't there yet, then the agent can't be reached. When the plugin isn't installed, then that is said, whatever Service is left.