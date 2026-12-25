---
title: Every transaction of the simulated broker fails and changes nothing on a database without the demo marker
status: open
firmness: exploratory
tags:
  - demo
  - decision:D-68
  - decision:D-263
origin:
  kind: agent
  ref: Author decisions D-55, D-68, D-233, D-234 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the product's simulated broker, 2026-12-24
  recorded_at: '2026-12-24T16:21:29.067Z'
semantic_text: Every transaction of the simulated broker fails and changes nothing on a database without the demo marker; so does every transaction on an account where the marker names another seed than the one the broker's prices are made with; the failure isn't reported as the broker's rejection of an order; the simulated broker creates no schema on a database without the demo marker.
rationale: A made-up broker on an owner's database would book made-up trades to their ledger, so nothing depends on the core checking once at its start.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 881a606691b8c01d07d9312d032244c040d92de2c46d91db3bf6d0d3d58b3a2f
semantic_inventory:
  - claim_key: CLAIM-E635C4F1889CC54B
    claim_text: Every transaction of the simulated broker fails and changes nothing on a database without the demo marker
    role: descriptive
    status: missing
    span:
      start: 0
      end: 105
    subjects:
      - execution.simulated_broker_databases
  - claim_key: CLAIM-C54271A7DC500EB6
    claim_text: so does every transaction on an account where the marker names another seed than the one the broker's prices are made with
    role: descriptive
    status: missing
    span:
      start: 107
      end: 229
    subjects:
      - execution.simulated_broker_databases
  - claim_key: CLAIM-CD9000832B4EA60E
    claim_text: the failure isn't reported as the broker's rejection of an order
    role: descriptive
    status: missing
    span:
      start: 231
      end: 295
    subjects:
      - execution.simulated_broker_databases
  - claim_key: CLAIM-F8959672462D6DC1
    claim_text: the simulated broker creates no schema on a database without the demo marker
    role: descriptive
    status: missing
    span:
      start: 297
      end: 373
    subjects:
      - execution.simulated_broker_databases
logic_claims:
  - CLAIM-E635C4F1889CC54B
  - CLAIM-C54271A7DC500EB6
  - CLAIM-CD9000832B4EA60E
  - CLAIM-F8959672462D6DC1
id: REQ-execution-simulated-broker-demo-only
type: req
---
Every transaction of the simulated broker fails and changes nothing on a database without the demo marker; so does every transaction on an account where the marker names another seed than the one the broker's prices are made with; the failure isn't reported as the broker's rejection of an order; the simulated broker creates no schema on a database without the demo marker.

## Context

A made-up broker on an owner's database would book made-up trades to their ledger, so nothing depends on the core checking once at its start. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-55, D-68, D-233, D-234 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the product's simulated broker, 2026-12-24.