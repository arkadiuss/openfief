---
title: An agent's ID for an intent counts within its fief and its install
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-253
  - decision:D-307
semantic_text: The ID that an agent gives an intent must stand for it only within the fief and the install of the agent's plugin that sent it, and must be 1 to 64 lower-case letters, digits and hyphens with no hyphen first.
rationale: 'An answer that an ID is taken would otherwise tell an agent of another''s intents. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decision D-307 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T01:31:50.000Z'
semantic_inventory:
  - claim_key: CLAIM-7B1F3D3B97EAA753
    claim_text: The ID that an agent gives an intent must stand for it only within the fief
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 75
    subjects:
      - execution.sent_name
  - claim_key: CLAIM-11C5059D6EDCC5F4
    claim_text: the install of the agent's plugin that sent it, and must be 1 to 64 lower-case letters, digits and hyphens with no hyphen first
    role: normative
    status: ontology_gap
    span:
      start: 80
      end: 207
    subjects:
      - execution.sent_name
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f3dd55e482b67a57431781caa5f734d2e755b465f2588febe680d5a7a1d4e253
logic_claims:
  - CLAIM-7B1F3D3B97EAA753
  - CLAIM-11C5059D6EDCC5F4
id: REQ-execution-sent-name-scoped
type: req
---
The ID that an agent gives an intent must stand for it only within the fief and the install of the agent's plugin that sent it, and must be 1 to 64 lower-case letters, digits and hyphens with no hyphen first.

## Context

An answer that an ID is taken would otherwise tell an agent of another's intents. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decision D-307 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26.