---
title: 'Only the owner, in a session of theirs, reads and sets what wakes a fief''s agent: its schedule, its cap on event wakes and its price move'
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-211
  - decision:D-260
  - decision:D-304
semantic_text: Only the owner, in a session of theirs, reads and sets a fief's wake schedule, its cap on event wakes and its price move; a new schedule wakes nobody for a time that has passed, but keeps a wake that was due under the last one and still waits; what is set in one call is stored all together or not at all, and a value set already changes nothing; each change is written to the audit log in the transaction that stores it.
rationale: The settings decide what an agent spends and how often it acts, and none gives it more authority, so a session is enough (D-304).
origin:
  kind: agent
  ref: docs/DESIGN.md, D-304 and D-260, with the coordinator session's brief on the owner's wake settings, 2027-01-02
  recorded_at: '2027-01-02T08:07:23.000Z'
semantic_inventory:
  - claim_key: CLAIM-26787B2FBF39FEC5
    claim_text: Only the owner, in a session of theirs, reads and sets a fief's wake schedule, its cap on event wakes and its price move
    role: descriptive
    status: missing
    span:
      start: 0
      end: 120
    subjects:
      - orchestration.owner_settings
  - claim_key: CLAIM-3E63FB032253ED18
    claim_text: a new schedule wakes nobody for a time that has passed, but keeps a wake that was due under the last one and still waits
    role: descriptive
    status: missing
    span:
      start: 122
      end: 242
    subjects:
      - orchestration.owner_settings
  - claim_key: CLAIM-41ED123100B567C2
    claim_text: what is set in one call is stored all together or not at all, and a value set already changes nothing
    role: descriptive
    status: missing
    span:
      start: 244
      end: 345
    subjects:
      - orchestration.owner_settings
  - claim_key: CLAIM-A0EA9753AC879A22
    claim_text: each change is written to the audit log in the transaction that stores it
    role: descriptive
    status: missing
    span:
      start: 347
      end: 420
    subjects:
      - orchestration.owner_settings
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: cd3d816ad5ce479ddcfa7fb5839a5cc3545269b5d7aa6e6429f0413a90a26492
logic_claims:
  - CLAIM-26787B2FBF39FEC5
  - CLAIM-3E63FB032253ED18
  - CLAIM-41ED123100B567C2
  - CLAIM-A0EA9753AC879A22
id: REQ-orchestration-owner-settings
type: req
---
Only the owner, in a session of theirs, reads and sets a fief's wake schedule, its cap on event wakes and its price move; a new schedule wakes nobody for a time that has passed, but keeps a wake that was due under the last one and still waits; what is set in one call is stored all together or not at all, and a value set already changes nothing; each change is written to the audit log in the transaction that stores it.

## Context

The settings decide what an agent spends and how often it acts, and none gives it more authority, so a session is enough (D-304).

## Source

docs/DESIGN.md, D-304 and D-260, with the coordinator session's brief on the owner's wake settings, 2027-01-02.