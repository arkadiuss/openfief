---
title: Given an agent that calls without end, when it is past its allowance, then nothing more is looked at
status: active
origin:
  kind: agent
  ref: Author decisions D-240, D-253 and D-307 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T03:58:11.000Z'
id: SCEN-orchestration-agent-tools-capped
type: scenario
---
Given 1,000 calls at once from one install, then those past its allowance are refused before the database is asked, and another agent's call is answered. After a while, then it may call again.