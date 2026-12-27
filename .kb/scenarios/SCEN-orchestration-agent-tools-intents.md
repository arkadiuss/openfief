---
title: Given an order the broker cancelled by itself, when its agent looks, then it isn't told that it withdrew it
status: active
origin:
  kind: agent
  ref: Author decisions D-240, D-253 and D-307 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T03:58:11.000Z'
id: SCEN-orchestration-agent-tools-intents
type: scenario
---
Given intents of an agent, when it reads, lists or withdraws them, then it finds those its own install sent and no other. When an order of an earlier install filled, then the agent is told of a fill and of no intent. When the broker cancels an order, then the agent reads that it ended, for no reason given. When it withdraws an order the owner placed by hand, then nothing changes. When the core logs its calls, then no line has what it wrote.