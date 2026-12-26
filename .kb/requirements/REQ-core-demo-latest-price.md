---
title: The demo's latest price is the last stored close that isn't after today
status: open
firmness: exploratory
tags:
  - control-plane
  - demo
  - decision:D-243
semantic_text: The latest price of a made-up instrument of the demo is its last stored close of today or before, and there is none when the last 28 days have no close.
rationale: No market-data connector lists the demo's instruments, and a later day's close is not known yet.
origin:
  kind: agent
  ref: Author decisions D-238, D-243, D-248, D-280 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-25
  recorded_at: '2026-12-25T06:48:52.000Z'
semantic_inventory:
  - claim_key: CLAIM-63E9D4839C3AA130
    claim_text: The latest price of a made-up instrument of the demo is its last stored close of today or before, and there is none when the last 28 days have no close
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 151
    subjects:
      - core.demo_latest_price
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8c264c66d846eae4112fa5cc1339c96c3b1ec7e2d6f8e50e14d03e8e8eded937
logic_claims:
  - CLAIM-63E9D4839C3AA130
id: REQ-core-demo-latest-price
type: req
---
The latest price of a made-up instrument of the demo is its last stored close of today or before, and there is none when the last 28 days have no close.

## Context

No market-data connector lists the demo's instruments, and a later day's close is not known yet.

## Source

Author decisions D-238, D-243, D-248, D-280 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-25.