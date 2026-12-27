---
title: No intent is taken while agents are off
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-212
semantic_text: The order gateway must take no intent while agents are switched off or while nobody can tell whether they are, asked in the transaction that stores the intent.
rationale: 'Turning agents off needs no passkey, so it is the owner''s quickest way to stop new orders (D-212). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-212 and D-301 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T03:24:20.000Z'
semantic_inventory:
  - claim_key: CLAIM-0697D2793F5A5259
    claim_text: The order gateway must take no intent while agents are switched off or while nobody can tell whether they are, asked in the transaction that stores the intent
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 158
    subjects:
      - execution.global_pause
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b3900af73778da6b0456a3cb5d31d11114611d319c7b2461b2b1c31d601fab9f
logic_claims:
  - CLAIM-0697D2793F5A5259
id: REQ-execution-global-pause
type: req
---
The order gateway must take no intent while agents are switched off or while nobody can tell whether they are, asked in the transaction that stores the intent.

## Context

Turning agents off needs no passkey, so it is the owner's quickest way to stop new orders (D-212). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-212 and D-301 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26.