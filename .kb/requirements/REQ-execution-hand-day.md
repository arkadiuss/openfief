---
title: The owner corrects the day of an order placed by hand
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-291
semantic_text: The owner can correct the day on which they placed an order until a transaction is matched to it.
rationale: A wrong day would otherwise keep the order's transaction from ever matching.
origin:
  kind: agent
  ref: Coordinator session's review of the matching of orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T21:13:06.567Z'
semantic_inventory:
  - claim_key: CLAIM-1C0AE02EB879B892
    claim_text: The owner can correct the day on which they placed an order until a transaction is matched to it
    role: descriptive
    status: missing
    span:
      start: 0
      end: 96
    subjects:
      - execution.hand_placed_day
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: eb91db54adf0d7a044e18de84b63c48dfd1a35228ed325b38d3c9f2d066f8065
logic_claims:
  - CLAIM-1C0AE02EB879B892
id: REQ-execution-hand-day
type: req
---
The owner can correct the day on which they placed an order until a transaction is matched to it.

## Context

A wrong day would otherwise keep the order's transaction from ever matching.

## Source

> **[D-291]** In manual mode (D-235) the intent keeps its reservation while it waits. The owner marks it placed, and the imported transaction that matches its instrument, side and quantity within five calendar days becomes its fill, at the price and fee the import reports.

docs/DESIGN.md, D-291, with the coordinator session's review of 2026-12-25.