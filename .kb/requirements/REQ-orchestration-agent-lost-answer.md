---
title: An agent is never told that nothing is kept of an intent unless that is known
status: open
firmness: exploratory
tags:
  - orchestration
  - decision:D-240
  - decision:D-242
semantic_text: While the core can't tell whether an agent's intent was stored, the agent's call must fail with UNAVAILABLE; only an intent the core knows not to have stored may be answered with a refusal.
rationale: 'An agent that is told that nothing is kept sends the order again under a new ID, and there are two. Under the same ID the second is refused (D-242). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-240 and D-242 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the coordinator session's fixes after the review of the agent's service, 2026-12-27
  recorded_at: '2026-12-27T08:35:12.000Z'
semantic_inventory:
  - claim_key: CLAIM-65ECAA99C63AC51D
    claim_text: While the core can't tell whether an agent's intent was stored, the agent's call must fail with UNAVAILABLE
    role: normative
    status: missing
    span:
      start: 0
      end: 107
    subjects:
      - orchestration.agent_unsure_outcome
  - claim_key: CLAIM-B45BCBC941491C55
    claim_text: only an intent the core knows not to have stored may be answered with a refusal
    role: normative
    status: ontology_gap
    span:
      start: 109
      end: 188
    subjects:
      - orchestration.agent_unsure_outcome
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c682b4521beb45b81ff26e54b4ad9d3d4309be9ab0bc9449fe95fd93f5599ae3
logic_claims:
  - CLAIM-65ECAA99C63AC51D
  - CLAIM-B45BCBC941491C55
id: REQ-orchestration-agent-lost-answer
type: req
---
While the core can't tell whether an agent's intent was stored, the agent's call must fail with UNAVAILABLE; only an intent the core knows not to have stored may be answered with a refusal.

## Context

An agent that is told that nothing is kept sends the order again under a new ID, and there are two. Under the same ID the second is refused (D-242). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-240 and D-242 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the coordinator session's fixes after the review of the agent's service, 2026-12-27.