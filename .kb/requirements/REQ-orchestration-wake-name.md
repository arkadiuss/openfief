---
title: What an agent calls its wake says nothing of other agents
status: open
firmness: exploratory
tags:
  - orchestration
  - decision:D-253
semantic_text: The core must know a wake towards its agent by a random name, never by its number, and must answer alike for another agent's wake and for a name no wake has.
rationale: 'The number of a wake is one count for the whole install, so it would tell an agent how often the others wake. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-240, D-253 and D-307 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T03:58:11.000Z'
semantic_inventory:
  - claim_key: CLAIM-AD5A2C68DB0DE76A
    claim_text: The core must know a wake towards its agent by a random name, never by its number, and must answer alike for another agent's wake and for a name no wake has
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 156
    subjects:
      - orchestration.opaque_alias
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f9bb1f123f7fd43acb0dc7644e5431cc32bcd284a9bec55570e1124cff69e787
logic_claims:
  - CLAIM-AD5A2C68DB0DE76A
id: REQ-orchestration-wake-name
type: req
---
The core must know a wake towards its agent by a random name, never by its number, and must answer alike for another agent's wake and for a name no wake has.

## Context

The number of a wake is one count for the whole install, so it would tell an agent how often the others wake. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-240, D-253 and D-307 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26.