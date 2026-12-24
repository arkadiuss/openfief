---
title: A core started for a demo adds the prices of every trading day since the demo was loaded, at its start and after each midnight
status: open
firmness: exploratory
tags:
  - demo
  - decision:D-36
  - decision:D-68
origin:
  kind: agent
  ref: Author decisions D-18, D-36, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's market, 2026-12-24
  recorded_at: '2026-12-24T14:21:51.777Z'
semantic_text: A core started for a demo adds the prices of every trading day since the demo was loaded, at its start and after each midnight; on a database without the demo marker it adds none.
rationale: The demo is loaded only when a deploy changes it, and a market that stands still between deploys has nothing to trade.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 227e8ac848cee550a3dea8a8fab343e2ae1f0448e48c24d346a7a6d3d18b413a
semantic_inventory:
  - claim_key: CLAIM-C4CC89FF9F4A53B0
    claim_text: A core started for a demo adds the prices of every trading day since the demo was loaded, at its start and after each midnight
    role: descriptive
    status: missing
    span:
      start: 0
      end: 126
    subjects:
      - demo.daily_prices
  - claim_key: CLAIM-315D3B333ED8A07C
    claim_text: on a database without the demo marker it adds none
    role: descriptive
    status: missing
    span:
      start: 128
      end: 178
    subjects:
      - demo.daily_prices
logic_claims:
  - CLAIM-C4CC89FF9F4A53B0
  - CLAIM-315D3B333ED8A07C
id: REQ-demo-price-each-trading-day
type: req
---
A core started for a demo adds the prices of every trading day since the demo was loaded, at its start and after each midnight; on a database without the demo marker it adds none.

## Context

The demo is loaded only when a deploy changes it, and a market that stands still between deploys has nothing to trade. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-18, D-36, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's market, 2026-12-24.