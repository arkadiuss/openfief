---
title: The simulated broker keeps its cash, holdings, orders, fills and events in PostgreSQL in a schema of its own
status: open
firmness: exploratory
tags:
  - demo
  - decision:D-55
  - decision:D-233
origin:
  kind: agent
  ref: Author decisions D-55, D-68, D-233, D-234 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the product's simulated broker, 2026-12-24
  recorded_at: '2026-12-24T16:21:27.453Z'
semantic_text: The simulated broker keeps its cash, holdings, orders, fills and events in PostgreSQL in a schema of its own; a restart or a second replica changes nothing of what the simulated broker reports; the days since the last call are made up for once, whichever replicas ask at the same time.
rationale: A broker outside the ledger has to go on where it was after a restart, or the gateway finds a difference that nobody made.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c8899d349369ef853d4fd883fdabf60979e5432a624c8d26ffd8866a01684c0c
semantic_inventory:
  - claim_key: CLAIM-341CB56AF9E6D3F5
    claim_text: The simulated broker keeps its cash, holdings, orders, fills and events in PostgreSQL in a schema of its own
    role: descriptive
    status: missing
    span:
      start: 0
      end: 108
    subjects:
      - execution.simulated_broker_records
  - claim_key: CLAIM-B16DF0786CAE2896
    claim_text: a restart or a second replica changes nothing of what the simulated broker reports
    role: descriptive
    status: missing
    span:
      start: 110
      end: 192
    subjects:
      - execution.simulated_broker_records
  - claim_key: CLAIM-8EC1B8742DB50176
    claim_text: the days since the last call are made up for once, whichever replicas ask at the same time
    role: descriptive
    status: missing
    span:
      start: 194
      end: 284
    subjects:
      - execution.simulated_broker_records
logic_claims:
  - CLAIM-341CB56AF9E6D3F5
  - CLAIM-B16DF0786CAE2896
  - CLAIM-8EC1B8742DB50176
id: REQ-execution-simulated-broker-stored
type: req
---
The simulated broker keeps its cash, holdings, orders, fills and events in PostgreSQL in a schema of its own; a restart or a second replica changes nothing of what the simulated broker reports; the days since the last call are made up for once, whichever replicas ask at the same time.

## Context

A broker outside the ledger has to go on where it was after a restart, or the gateway finds a difference that nobody made. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-55, D-68, D-233, D-234 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the product's simulated broker, 2026-12-24.