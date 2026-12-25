---
title: A fief that becomes active wakes its agent once, at once and outside the day's cap, for the first time or again after a kill or a suspension
status: open
firmness: exploratory
tags:
  - decision:D-260
  - decision:D-275
  - control-plane
semantic_text: A fief that becomes active, for the first time or again after a kill or a suspension, wakes its agent once, at once and outside the day's cap; a kill or a suspension that comes before that wake started means no wake for it, also once it is over.
rationale: The agent of a new fief would otherwise wait for its first close, and the owner would see nothing of it until then.
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260 as approved on 2026-12-25, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the wake of a fief that becomes active, 2026-12-25
  recorded_at: '2026-12-25T11:52:05.000Z'
semantic_inventory:
  - claim_key: CLAIM-13260964D4FFA964
    claim_text: A fief that becomes active, for the first time or again after a kill or a suspension, wakes its agent once, at once and outside the day's cap
    role: descriptive
    status: missing
    span:
      start: 0
      end: 141
    subjects:
      - orchestration.activation
  - claim_key: CLAIM-6C4AC4BD8E5E4A0E
    claim_text: a kill or a suspension that comes before that wake started means no wake for it, also once it is over
    role: definition
    status: ontology_gap
    span:
      start: 143
      end: 244
    subjects:
      - orchestration.activation
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b05b7ca9fb047e0369152bef55a5a3eb4d414de51e07b7e88231da8b115d851d
logic_claims:
  - CLAIM-13260964D4FFA964
  - CLAIM-6C4AC4BD8E5E4A0E
id: REQ-orchestration-activation
type: req
---
A fief that becomes active, for the first time or again after a kill or a suspension, wakes its agent once, at once and outside the day's cap; a kill or a suspension that comes before that wake started means no wake for it, also once it is over.

## Context

The agent of a new fief would otherwise wait for its first close, and the owner would see nothing of it until then.

## Source

Author decisions D-212, D-239, D-260 as approved on 2026-12-25, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the wake of a fief that becomes active, 2026-12-25.