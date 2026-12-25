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
semantic_text: Every transaction of the simulated broker fails and changes nothing on a database without the demo marker; the failure isn't reported as the broker's rejection of an order; the simulated broker creates no schema on a database without the demo marker.
rationale: A made-up broker on an owner's database would book made-up trades to their ledger, so nothing depends on the core checking once at its start.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8ba5b15683cd6f64e0bcc57acdc50ae4e139db1c50589848722c0385b1b8bc9e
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
  - claim_key: CLAIM-CD9000832B4EA60E
    claim_text: the failure isn't reported as the broker's rejection of an order
    role: descriptive
    status: missing
    span:
      start: 107
      end: 171
    subjects:
      - execution.simulated_broker_databases
  - claim_key: CLAIM-F8959672462D6DC1
    claim_text: the simulated broker creates no schema on a database without the demo marker
    role: descriptive
    status: missing
    span:
      start: 173
      end: 249
    subjects:
      - execution.simulated_broker_databases
logic_claims:
  - CLAIM-E635C4F1889CC54B
  - CLAIM-CD9000832B4EA60E
  - CLAIM-F8959672462D6DC1
id: REQ-execution-simulated-broker-demo-only
type: req
---
Every transaction of the simulated broker fails and changes nothing on a database without the demo marker; the failure isn't reported as the broker's rejection of an order; the simulated broker creates no schema on a database without the demo marker.

## Context

A made-up broker on an owner's database would book made-up trades to their ledger, so nothing depends on the core checking once at its start. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-55, D-68, D-233, D-234 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the product's simulated broker, 2026-12-24.