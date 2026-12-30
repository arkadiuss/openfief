---
title: An instance whose sync can't be planned must not be tried again by a scheduler tick before five minutes have passed.
status: open
firmness: exploratory
tags:
  - connectors
semantic_text: An instance whose sync can't be planned must not be tried again by a scheduler tick before five minutes have passed.
rationale: 'This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change. The instance due longest syncs first and one worker is the default (D-189), so an instance that never gets a next sync would be first at every tick and keep every other one from syncing.'
origin:
  kind: agent
  ref: The review of 2026-12-30 of the change for the author's first real deployment; D-49, D-94 and D-189 in docs/DESIGN.md
  recorded_at: '2026-12-30T01:11:38.000Z'
semantic_inventory:
  - claim_key: CLAIM-99BD8CB6E99246AE
    claim_text: An instance whose sync can't be planned must not be tried again by a scheduler tick before five minutes have passed
    role: normative
    status: missing
    span:
      start: 0
      end: 115
    subjects:
      - ingest.unplanned_sync
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d28b9930dbf638797672f9e21acc709b10cce8995da9cffda7a7621d439481b8
logic_claims:
  - CLAIM-99BD8CB6E99246AE
id: REQ-ingest-unplanned-sync-waits
type: req
---
An instance whose sync can't be planned must not be tried again by a scheduler tick before five minutes have passed.

## Context

This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change. The instance due longest syncs first and one worker is the default (D-189), so an instance that never gets a next sync would be first at every tick and keep every other one from syncing.

## Source

The review of 2026-12-30 of the change for the author's first real deployment; D-49, D-94 and D-189 in docs/DESIGN.md.