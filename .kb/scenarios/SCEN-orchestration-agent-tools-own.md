---
title: Given an agent that is awake, when anyone else names its wake, then they learn nothing
status: active
origin:
  kind: agent
  ref: Author decisions D-240, D-253 and D-307 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T03:58:11.000Z'
id: SCEN-orchestration-agent-tools-own
type: scenario
---
Given a wake, when its agent calls in it, then it reads its fief, thesis and closes. When another agent or install names it, or anyone a wake there isn't, then they get the same refusal. When the agent asks for an instrument its fief neither may buy nor holds, then it gets that refusal too. When it may not call now, then it is told why.