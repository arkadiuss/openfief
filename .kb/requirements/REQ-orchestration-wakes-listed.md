---
title: A fief's wakes are listed with those its reviews keep
status: open
firmness: exploratory
tags:
  - orchestration
  - decision:D-298
semantic_text: The list of a fief's wakes must hold its wakes newest first and also every forgotten wake that left a review of any install, and must never hold a wake of another fief.
rationale: 'D-298 says reviews are kept and shown as a history. This requirement is exploratory: which wakes the history lists is the implementation''s reading, for the author to confirm.'
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298, with the coordinator session's brief on reading the agent's reviews, 2027-01-01
  recorded_at: '2027-01-01T21:41:57.000Z'
semantic_inventory:
  - claim_key: CLAIM-CECACE80589D6195
    claim_text: The list of a fief's wakes must hold its wakes newest first
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 59
    subjects:
      - orchestration.wake_list
  - claim_key: CLAIM-6F6DD8573674CF5E
    claim_text: also every forgotten wake that left a review of any install, and must never hold a wake of another fief
    role: normative
    status: ontology_gap
    span:
      start: 64
      end: 167
    subjects:
      - orchestration.wake_list
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 0c7b673dbbc3551b403e30051171900712304e89452f49a58e2669b3640200dd
logic_claims:
  - CLAIM-CECACE80589D6195
  - CLAIM-6F6DD8573674CF5E
id: REQ-orchestration-wakes-listed
type: req
---
The list of a fief's wakes must hold its wakes newest first and also every forgotten wake that left a review of any install, and must never hold a wake of another fief.

## Context

D-298 says reviews are kept and shown as a history. This requirement is exploratory: which wakes the history lists is the implementation's reading, for the author to confirm.

## Source

docs/DESIGN.md, D-298, with the coordinator session's brief on reading the agent's reviews, 2027-01-01.