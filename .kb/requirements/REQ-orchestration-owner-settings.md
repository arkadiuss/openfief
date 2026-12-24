---
title: Only the owner, in a session of theirs, sets a fief's wake schedule and its cap on event wakes
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-211
  - decision:D-260
semantic_text: Only the owner, in a session of theirs, sets a fief's wake schedule and its cap on event wakes; a new schedule wakes nobody for a time that has passed, but keeps a wake that was due under the last one and still waits; each change is written to the audit log in the transaction that stores it.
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
  - claim_key: CLAIM-3E63FB032253ED18
    claim_text: a new schedule wakes nobody for a time that has passed, but keeps a wake that was due under the last one and still waits
    role: descriptive
    status: missing
    span:
      start: 96
      end: 216
    subjects:
      - orchestration.owner_settings
  - claim_key: CLAIM-A0EA9753AC879A22
    claim_text: each change is written to the audit log in the transaction that stores it
    role: descriptive
    status: missing
    span:
      start: 218
      end: 291
    subjects:
      - orchestration.owner_settings
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 94671f8b6b25d685bee10cff756dadfef47ebfd3a0d612c414554a55e03fc5f6
logic_claims:
  - CLAIM-663AA018AE28B1C3
  - CLAIM-3E63FB032253ED18
  - CLAIM-A0EA9753AC879A22
id: REQ-orchestration-owner-settings
type: req
---
Only the owner, in a session of theirs, sets a fief's wake schedule and its cap on event wakes; a new schedule wakes nobody for a time that has passed, but keeps a wake that was due under the last one and still waits; each change is written to the audit log in the transaction that stores it.

## Context

The schedule and the cap decide what an agent spends and how often it acts, and neither gives it more authority.

## Source

Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24.