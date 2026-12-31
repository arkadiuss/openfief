---
title: 'An agent is a plugin that runs out of process in its own sandbox and speaks the agent contract over Connect RPC: the orchestrator wakes it by calling its service, and it calls OpenFief''s tools on the core''s plugin port.'
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-253#1
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: 'An agent is a plugin that runs out of process in its own sandbox and speaks the agent contract over Connect RPC: the orchestrator wakes it by calling its service, and it calls OpenFief''s tools on the core''s plugin port.'
origin:
  kind: import
  ref: design-decisions:D-253#1
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-4B480D0E053E5F73
    claim_text: 'An agent is a plugin that runs out of process in its own sandbox and speaks the agent contract over Connect RPC: the orchestrator wakes it by calling its service, and it calls OpenFief''s tools on the core''s plugin port'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 218
    subjects:
      - orchestration.agent_is_a_sandboxed_plugin
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: bdb8e7e34c5c95d4bfb230d82855d73088f34d9e7efa64b3b0f10e1c9f17c67d
logic_claims:
  - CLAIM-4B480D0E053E5F73
id: REQ-decision-d253-1-agent-is-a-sandboxed-plugin
type: req
---
An agent is a plugin that runs out of process in its own sandbox and speaks the agent contract over Connect RPC: the orchestrator wakes it by calling its service, and it calls OpenFief's tools on the core's plugin port.

## Context

An agent gets no way in or out that another plugin lacks, and none but the core to talk to.

## Source

> An agent is a plugin (GR-10) that runs out of process in its own sandbox and speaks the agent contract over Connect RPC, as every plugin does (D-11): the orchestrator wakes it by calling its service, and it calls OpenFief's tools on the core's plugin port.

docs/DESIGN.md, D-253.