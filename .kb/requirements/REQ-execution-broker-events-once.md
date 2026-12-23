---
title: Every event of our orders is booked once, or kept
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-247
  - decision:D-249
semantic_text: Every event the broker reports of our orders is stored once, with its number among those of its order, before it is booked to the ledger, and what became of it is recorded; one that can't be booked as it is, is kept apart and announced.
rationale: The broker reports at least once and in any order, and may never report an event again. A fill is always booked (D-247).
origin:
  kind: agent
  ref: The coordinator session's brief to fix what an independent review of the order gateway found, under author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, 2026-12-23
  recorded_at: '2026-12-23T23:35:02.163Z'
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
  - claim_key: CLAIM-BAF3E0D20B38E7A0
    claim_text: one that can't be booked as it is, is kept apart and announced
    role: normative
    status: missing
    span:
      start: 173
      end: 235
    subjects:
      - execution.broker_events_once
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 801d637b9a3199c482d198f1a9e74ceea31ea466291d17b6b9e05bee3f70996a
logic_claims:
  - CLAIM-3D63AA01459F2D32
  - CLAIM-BAF3E0D20B38E7A0
id: REQ-execution-broker-events-once
type: req
---
Every event the broker reports of our orders is stored once, with its number among those of its order, before it is booked to the ledger, and what became of it is recorded; one that can't be booked as it is, is kept apart and announced.

## Context

The broker reports at least once and in any order, and may never report an event again. A fill is always booked (D-247).

## Source

> **[D-247]** A fill is the broker's fact and is always booked: whole, its fee netted against its own proceeds, and keyed by the broker's execution ID, so a repeat changes nothing.

The coordinator session's brief to fix what an independent review of the order gateway found, under author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, 2026-12-23.