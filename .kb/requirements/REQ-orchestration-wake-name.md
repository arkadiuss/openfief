---
title: What an agent calls its wake says nothing of other agents
status: open
firmness: exploratory
tags:
  - orchestration
  - decision:D-253
semantic_text: The core must know a wake towards its agent by a random name, never by its number, and must answer alike for another fief's wake and for a name no wake has.
rationale: 'The number of a wake is one count for the whole install, so it would tell an agent how often the others wake. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decision D-253 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-26T21:23:34.000Z'
semantic_inventory:
  - claim_key: CLAIM-9C5C2634F7F287C0
    claim_text: The core must know a wake towards its agent by a random name, never by its number, and must answer alike for another fief's wake and for a name no wake has
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 155
    subjects:
      - orchestration.opaque_alias
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 95414675fc34b76ed9b034798ab06493c9f50385e73db6557f38c9560e7103c0
logic_claims:
  - CLAIM-9C5C2634F7F287C0
id: REQ-orchestration-wake-name
type: req
---
The core must know a wake towards its agent by a random name, never by its number, and must answer alike for another fief's wake and for a name no wake has.

## Context

The number of a wake is one count for the whole install, so it would tell an agent how often the others wake. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decision D-253 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26.