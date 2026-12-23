---
title: A fill is booked to its order, its fief's budget and its lots in one transaction, once, whatever arrives at the same time
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-247
  - decision:D-249
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T11:55:50.886Z'
semantic_text: A fill is booked to its order, its fief's budget and its lots in one transaction, once, whatever arrives at the same time; one booked to another order is refused.
rationale: Fills are keyed by the broker's execution ID and booked once (D-247), and a cancel's confirmation can cross them (D-249).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4b38ddc0434c04c3a958ec8b245f5be1cb428da95fce33ec3601230c8e71db88
semantic_inventory:
  - claim_key: CLAIM-07301B20DC377261
    claim_text: A fill is booked to its order, its fief's budget and its lots in one transaction, once, whatever arrives at the same time
    role: descriptive
    status: missing
    span:
      start: 0
      end: 121
    subjects:
      - execution.fill_booking_transaction
  - claim_key: CLAIM-88DA2C85A742E7E2
    claim_text: one booked to another order is refused
    role: descriptive
    status: missing
    span:
      start: 123
      end: 161
    subjects:
      - execution.fill_booking_transaction
logic_claims:
  - CLAIM-07301B20DC377261
  - CLAIM-88DA2C85A742E7E2
id: REQ-execution-fill-booked-in-one-transaction
type: req
---
A fill is booked to its order, its fief's budget and its lots in one transaction, once, whatever arrives at the same time; one booked to another order is refused.

## Context

Fills are keyed by the broker's execution ID and booked once (D-247), and a cancel's confirmation can cross them (D-249). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23.