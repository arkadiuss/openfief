---
title: A core that would let the owner propose a fief without serving the kills doesn't start
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
origin:
  kind: agent
  ref: Author decisions D-239, D-250, D-265 and D-270 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-30T10:55:27.567Z'
semantic_text: A core that would let the owner propose a fief without serving the kills doesn't start; with trading off neither proposing a fief nor clearing a kill is served.
rationale: The owner must never be able to start an agent they can't stop.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b504b9e1f9a82b4a0373d7d8eae674024bb1b44f78cd173d98b95683fa60cdef
semantic_inventory:
  - claim_key: CLAIM-162BF2D634323462
    claim_text: A core that would let the owner propose a fief without serving the kills doesn't start
    role: descriptive
    status: missing
    span:
      start: 0
      end: 86
    subjects:
      - core.kills_beside_proposing
  - claim_key: CLAIM-788B78545088EB9A
    claim_text: with trading off neither proposing a fief nor clearing a kill is served
    role: descriptive
    status: missing
    span:
      start: 88
      end: 159
    subjects:
      - core.kills_beside_proposing
logic_claims:
  - CLAIM-162BF2D634323462
  - CLAIM-788B78545088EB9A
id: REQ-core-no-fief-without-kills
type: req
---
A core that would let the owner propose a fief without serving the kills doesn't start; with trading off neither proposing a fief nor clearing a kill is served.

## Context

The owner must never be able to start an agent they can't stop. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-239, D-250, D-265 and D-270 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27.