---
title: An intent sent again is told that its ID is taken, whatever would refuse a new one
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-242
  - decision:D-248
semantic_text: An intent that an agent submits under an ID its fief already has an intent of must be told that the ID is taken, also when a kill, the fief's mode or state or the intent's own expiry would refuse a new one. When it can't be read whether the ID is taken, the agent must be told that the gateway is unavailable, not that nothing was kept.
rationale: 'An agent that lost the first answer would otherwise be told that nothing was kept of an intent that was taken. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-242 and D-248 in section 4 of docs/DESIGN.md, with the finding of a review of the agents' contract, 2026-12-30
  recorded_at: '2026-12-30T10:43:20.000Z'
semantic_inventory:
  - claim_key: CLAIM-3ED95567839FD7EF
    claim_text: An intent that an agent submits under an ID its fief already has an intent of must be told that the ID is taken, also when a kill, the fief's mode or state or the intent's own expiry would refuse a new one
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 205
    subjects:
      - execution.resent_intent_told_taken
  - claim_key: CLAIM-E2425F9C70B386B8
    claim_text: When it can't be read whether the ID is taken, the agent must be told that the gateway is unavailable, not that nothing was kept
    role: condition
    status: missing
    span:
      start: 207
      end: 335
    subjects:
      - execution.resent_intent_told_taken
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 9bb7907a67eb8b77aff744d5910b36fda964b72d08e0c4cbe024bf913315250d
logic_claims:
  - CLAIM-3ED95567839FD7EF
  - CLAIM-E2425F9C70B386B8
id: REQ-execution-resent-intent-told-taken
type: req
---
An intent that an agent submits under an ID its fief already has an intent of must be told that the ID is taken, also when a kill, the fief's mode or state or the intent's own expiry would refuse a new one. When it can't be read whether the ID is taken, the agent must be told that the gateway is unavailable, not that nothing was kept.

## Context

An agent that lost the first answer would otherwise be told that nothing was kept of an intent that was taken. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-242 and D-248 in section 4 of docs/DESIGN.md, with the finding of a review of the agents' contract, 2026-12-30.