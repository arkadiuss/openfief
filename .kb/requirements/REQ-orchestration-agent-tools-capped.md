---
title: Each install's tool calls are capped
status: open
firmness: exploratory
tags:
  - orchestration
  - decision:D-253
semantic_text: The core must bound how many calls an install of an agent makes in a second and at the same time, before a call reaches the database.
rationale: 'An agent that loops would otherwise take the core''s connections from everyone. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-240, D-253 and D-307 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T03:58:11.000Z'
semantic_inventory:
  - claim_key: CLAIM-F209A9FAFFEF8D15
    claim_text: The core must bound how many calls an install of an agent makes in a second and at the same time, before a call reaches the database
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 132
    subjects:
      - orchestration.call_allowance
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 825907f46969d58ebee05b3fe1e43f26c2008e722126f9ca6db7204cddd27c1f
logic_claims:
  - CLAIM-F209A9FAFFEF8D15
id: REQ-orchestration-agent-tools-capped
type: req
---
The core must bound how many calls an install of an agent makes in a second and at the same time, before a call reaches the database.

## Context

An agent that loops would otherwise take the core's connections from everyone. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-240, D-253 and D-307 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26.