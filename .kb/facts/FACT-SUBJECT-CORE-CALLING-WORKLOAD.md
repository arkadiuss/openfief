---
title: Calling Workload Identity
status: active
fact_kind: subject
subject_key: core.calling_workload
origin:
  kind: agent
  ref: Author decisions D-240, D-253 and D-307 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T04:43:18.000Z'
id: FACT-SUBJECT-CORE-CALLING-WORKLOAD
type: fact
---
The identity, proven by a projected token, under which a workload in the cluster calls the service that trades. It is not the owner's session and not a view plugin's identity.