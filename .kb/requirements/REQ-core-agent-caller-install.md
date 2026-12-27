---
title: An agent calls as one install of its plugin
status: open
firmness: exploratory
tags:
  - core
  - decision:D-253
  - decision:D-307
semantic_text: The core must answer AgentToolsService only to the token of an installed plugin whose running version may use agent, must know the caller as that one install, and must refuse the token of an earlier one.
rationale: 'A reinstalled agent is another agent (D-307), and its name stays the same. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-240, D-253 and D-307 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T03:58:11.000Z'
semantic_inventory:
  - claim_key: CLAIM-0F1C234515FA8C64
    claim_text: The core must answer AgentToolsService only to the token of an installed plugin whose running version may use agent, must know the caller as that one install, and must refuse the token of an earlier one
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 202
    subjects:
      - core.calling_workload
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 57697a47e244b19bc7ac8518ba31745906247395edf661a3eb58846d76d8d1f6
logic_claims:
  - CLAIM-0F1C234515FA8C64
id: REQ-core-agent-caller-install
type: req
---
The core must answer AgentToolsService only to the token of an installed plugin whose running version may use agent, must know the caller as that one install, and must refuse the token of an earlier one.

## Context

A reinstalled agent is another agent (D-307), and its name stays the same. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-240, D-253 and D-307 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26.