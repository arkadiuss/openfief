---
title: Every event of our orders is booked once, or kept
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-247
  - decision:D-249
semantic_text: Every event the broker reports of our orders is stored once, with its number among those of its order, before it is booked to the ledger, and what became of it is recorded.
rationale: The broker reports at least once and in any order, and a fill is always booked (D-247).
origin:
  kind: agent
  ref: Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23
  recorded_at: '2026-12-23T21:13:32.007Z'
semantic_inventory:
  - claim_key: CLAIM-3D63AA01459F2D32
    claim_text: Every event the broker reports of our orders is stored once, with its number among those of its order, before it is booked to the ledger, and what became of it is recorded
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 171
    subjects:
      - execution.broker_events_once
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7a850797a81e55f76642a802d664c7498684986bca860c8d424fbd753c718f8d
logic_claims:
  - CLAIM-3D63AA01459F2D32
id: REQ-execution-broker-events-once
type: req
---
Every event the broker reports of our orders is stored once, with its number among those of its order, before it is booked to the ledger, and what became of it is recorded.

## Context

The broker reports at least once and in any order, and a fill is always booked (D-247).

## Source

> **[D-247]** A fill is the broker's fact and is always booked: whole, its fee netted against its own proceeds, and keyed by the broker's execution ID, so a repeat changes nothing.

Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23.