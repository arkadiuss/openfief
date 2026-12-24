---
title: The simulated market fills a buy on the first trading day whose price is at or under its limit, and a sale on the first at or above it, counting from the day it was placed on
status: open
firmness: exploratory
tags:
  - demo
  - decision:D-233
  - decision:D-263
origin:
  kind: agent
  ref: Author decisions D-18, D-36, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's market, 2026-12-24
  recorded_at: '2026-12-24T14:21:55.000Z'
semantic_text: The simulated market fills a buy on the first trading day whose price is at or under its limit, and a sale on the first at or above it, counting from the day it was placed on; it fills an order whole, at that day's price, with a flat fee; what it reports doesn't depend on how often it is asked.
rationale: The demo's agent trades made-up instruments at a simulated broker, which needs a market that moves on its own and that anyone can follow from the prices shown.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 00237a1d4595b297e745e1f7ead2e35e2789eb0d568dd99c39454a42b70271f9
semantic_inventory:
  - claim_key: CLAIM-EA0A2D9DE2143F73
    claim_text: The simulated market fills a buy on the first trading day whose price is at or under its limit, and a sale on the first at or above it, counting from the day it was placed on
    role: descriptive
    status: missing
    span:
      start: 0
      end: 174
    subjects:
      - execution.simulated_market
  - claim_key: CLAIM-979AB5B046AF45A5
    claim_text: it fills an order whole, at that day's price, with a flat fee
    role: descriptive
    status: missing
    span:
      start: 176
      end: 237
    subjects:
      - execution.simulated_market
  - claim_key: CLAIM-A5F5A326E8EE2D5D
    claim_text: what it reports doesn't depend on how often it is asked
    role: descriptive
    status: missing
    span:
      start: 239
      end: 294
    subjects:
      - execution.simulated_market
logic_claims:
  - CLAIM-EA0A2D9DE2143F73
  - CLAIM-979AB5B046AF45A5
  - CLAIM-A5F5A326E8EE2D5D
id: REQ-execution-simulated-market
type: req
---
The simulated market fills a buy on the first trading day whose price is at or under its limit, and a sale on the first at or above it, counting from the day it was placed on; it fills an order whole, at that day's price, with a flat fee; what it reports doesn't depend on how often it is asked.

## Context

The demo's agent trades made-up instruments at a simulated broker, which needs a market that moves on its own and that anyone can follow from the prices shown. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-18, D-36, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's market, 2026-12-24.