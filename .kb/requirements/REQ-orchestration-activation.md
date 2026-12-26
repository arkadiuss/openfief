---
title: A fief that becomes active wakes its agent once, at once and outside the day's cap, for the first time or again after a kill or a suspension
status: open
firmness: exploratory
tags:
  - decision:D-260
  - decision:D-275
  - control-plane
semantic_text: A fief that becomes active, for the first time or again after a kill or a suspension, wakes its agent once, at once and outside the day's cap, or, when agents are switched off or their permissions aren't enforced then, once that is over; a kill or a suspension that comes before that wake started means no wake for it, also once it is over.
rationale: The agent of a new fief would otherwise wait for its first close, and the owner would see nothing of it until then.
origin:
  kind: agent
  ref: Author decisions D-212, D-260 and D-261 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief that becomes active while agents are off, 2026-12-26
  recorded_at: '2026-12-26T03:33:43.000Z'
semantic_inventory:
  - claim_key: CLAIM-4EBC4022C9615047
    claim_text: A fief that becomes active, for the first time or again after a kill or a suspension, wakes its agent once, at once and outside the day's cap, or, when agents are switched off or their permissions aren't enforced then, once that is over
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 236
    subjects:
      - orchestration.activation
  - claim_key: CLAIM-6C4AC4BD8E5E4A0E
    claim_text: a kill or a suspension that comes before that wake started means no wake for it, also once it is over
    role: definition
    status: ontology_gap
    span:
      start: 238
      end: 339
    subjects:
      - orchestration.activation
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 46a9fb4a024fff4d222b67df31ae09b2dc6ddad3ab7771d65302228cf8fdba9a
logic_claims:
  - CLAIM-4EBC4022C9615047
  - CLAIM-6C4AC4BD8E5E4A0E
id: REQ-orchestration-activation
type: req
---
A fief that becomes active, for the first time or again after a kill or a suspension, wakes its agent once, at once and outside the day's cap, or, when agents are switched off or their permissions aren't enforced then, once that is over; a kill or a suspension that comes before that wake started means no wake for it, also once it is over.

## Context

The agent of a new fief would otherwise wait for its first close, and the owner would see nothing of it until then.

## Source

Author decisions D-212, D-260 and D-261 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief that becomes active while agents are off, 2026-12-26.