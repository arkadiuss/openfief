---
title: Two long IDs that differ at their end
status: active
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway's settings and the bounds on what an agent and a broker name, 2026-12-25
  recorded_at: '2026-12-25T14:13:26.982Z'
id: SCEN-execution-broker-long-ids
type: scenario
---
Given a broker that names two executions by 66,000 letters that differ at the last alone
When the gateway reads both
Then both are booked, each under an ID of its own of at most 128 bytes.