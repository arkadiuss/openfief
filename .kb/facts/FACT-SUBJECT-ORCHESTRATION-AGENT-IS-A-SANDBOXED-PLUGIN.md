---
title: Orchestration Agent Is A Sandboxed Plugin
status: active
fact_kind: subject
subject_key: orchestration.agent_is_a_sandboxed_plugin
origin:
  kind: agent
  ref: design-decisions:D-253#1
  recorded_at: '2026-12-31T19:28:20.000Z'
id: FACT-SUBJECT-ORCHESTRATION-AGENT-IS-A-SANDBOXED-PLUGIN
type: fact
---
What D-253 decides on this: An agent is a plugin that runs out of process in its own sandbox and speaks the agent contract over Connect RPC: the orchestrator wakes it by calling its service, and it calls OpenFief's tools on the core's plugin port.