---
title: The simulated broker goes by its database's time, one for all replicas, unless a past time is played
status: open
firmness: exploratory
tags:
  - demo
  - decision:D-233
  - decision:D-263
semantic_text: The simulated broker goes by its database's time, one for all replicas, unless a past time is played; it tries an order on each day from the one it was placed on, and on a day whose price comes late until the price is there or the day is over; it reports the fills of one day in the order the orders were placed; while the prices can't be read, a cancel takes hold and every other call fails, and the days are made up for later.
rationale: One replica with a wrong clock mustn't move an account into the future, a price that comes late mustn't be missed, and a kill mustn't wait for prices.
origin:
  kind: agent
  ref: Author decisions D-18, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the product's simulated broker, 2026-12-25
  recorded_at: '2026-12-25T00:58:34.211Z'
semantic_inventory:
  - claim_key: CLAIM-E086644FC41F9D05
    claim_text: The simulated broker goes by its database's time, one for all replicas, unless a past time is played
    role: exception
    status: ontology_gap
    span:
      start: 0
      end: 100
    subjects:
      - execution.simulated_broker_days
  - claim_key: CLAIM-9BF2DD05C6CBBBE0
    claim_text: it tries an order on each day from the one it was placed on, and on a day whose price comes late until the price is there or the day is over
    role: descriptive
    status: missing
    span:
      start: 102
      end: 242
    subjects:
      - execution.simulated_broker_days
  - claim_key: CLAIM-3D903CBAB6D07DAA
    claim_text: it reports the fills of one day in the order the orders were placed
    role: descriptive
    status: missing
    span:
      start: 244
      end: 311
    subjects:
      - execution.simulated_broker_days
  - claim_key: CLAIM-4C2106C4DAC8043A
    claim_text: while the prices can't be read, a cancel takes hold and every other call fails, and the days are made up for later
    role: normative
    status: missing
    span:
      start: 313
      end: 427
    subjects:
      - execution.simulated_broker_days
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4104347f96bf34c8eaa9eb18ef7badb370479ddb8aae9c25961f256ce7b956b4
logic_claims:
  - CLAIM-E086644FC41F9D05
  - CLAIM-9BF2DD05C6CBBBE0
  - CLAIM-3D903CBAB6D07DAA
  - CLAIM-4C2106C4DAC8043A
id: REQ-execution-simulated-broker-days
type: req
---
The simulated broker goes by its database's time, one for all replicas, unless a past time is played; it tries an order on each day from the one it was placed on, and on a day whose price comes late until the price is there or the day is over; it reports the fills of one day in the order the orders were placed; while the prices can't be read, a cancel takes hold and every other call fails, and the days are made up for later.

## Context

One replica with a wrong clock mustn't move an account into the future, a price that comes late mustn't be missed, and a kill mustn't wait for prices. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-18, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the product's simulated broker, 2026-12-25.