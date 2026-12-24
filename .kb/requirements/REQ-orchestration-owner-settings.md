---
title: Only the owner, in a session of theirs, sets a fief's wake schedule and its cap on event wakes
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-211
  - decision:D-260
semantic_text: Only the owner, in a session of theirs, sets a fief's wake schedule and its cap on event wakes; a new schedule wakes nobody for a time that has passed; each change is written to the audit log in the transaction that stores it.
rationale: The schedule and the cap decide what an agent spends and how often it acts, and neither gives it more authority.
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24
  recorded_at: '2026-12-24T15:45:15.075Z'
semantic_inventory:
  - claim_key: CLAIM-663AA018AE28B1C3
    claim_text: Only the owner, in a session of theirs, sets a fief's wake schedule and its cap on event wakes
    role: descriptive
    status: missing
    span:
      start: 0
      end: 94
    subjects:
      - orchestration.owner_settings
  - claim_key: CLAIM-8F29825032E7BE6B
    claim_text: a new schedule wakes nobody for a time that has passed
    role: descriptive
    status: missing
    span:
      start: 96
      end: 150
    subjects:
      - orchestration.owner_settings
  - claim_key: CLAIM-A0EA9753AC879A22
    claim_text: each change is written to the audit log in the transaction that stores it
    role: descriptive
    status: missing
    span:
      start: 152
      end: 225
    subjects:
      - orchestration.owner_settings
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ef8d6f4eb79d37a9c560fba4b8185b424681bbcb62f59d0d9c571affe0bb7683
logic_claims:
  - CLAIM-663AA018AE28B1C3
  - CLAIM-8F29825032E7BE6B
  - CLAIM-A0EA9753AC879A22
id: REQ-orchestration-owner-settings
type: req
---
Only the owner, in a session of theirs, sets a fief's wake schedule and its cap on event wakes; a new schedule wakes nobody for a time that has passed; each change is written to the audit log in the transaction that stores it.

## Context

The schedule and the cap decide what an agent spends and how often it acts, and neither gives it more authority.

## Source

Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24.