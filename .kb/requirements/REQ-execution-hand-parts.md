---
title: Trades of one day that make up an order are its fill
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-291
semantic_text: The only transactions of one day that make up exactly a marked order's quantity, on its account and in its instrument, side and currency, are its fill.
rationale: Institutions fill an order in parts. Where several sets of transactions would do, or one could belong to another order, nothing is chosen and the owner is asked.
origin:
  kind: agent
  ref: Coordinator session's brief for orders placed by hand that are filled in parts, 2026-12-26
  recorded_at: '2026-12-26T01:43:45.584Z'
semantic_inventory:
  - claim_key: CLAIM-7A73180AD0F7770A
    claim_text: The only transactions of one day that make up exactly a marked order's quantity, on its account and in its instrument, side and currency, are its fill
    role: descriptive
    status: missing
    span:
      start: 0
      end: 150
    subjects:
      - execution.hand_parts
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 50fa948df8c7e13336e55a2692e6de8a1f8df66d170f272ce443b84f5734297b
logic_claims:
  - CLAIM-7A73180AD0F7770A
id: REQ-execution-hand-parts
type: req
---
The only transactions of one day that make up exactly a marked order's quantity, on its account and in its instrument, side and currency, are its fill.

## Context

Institutions fill an order in parts. Where several sets of transactions would do, or one could belong to another order, nothing is chosen and the owner is asked.

## Source

> **[D-291]** In manual mode (D-235) the intent keeps its reservation while it waits. The owner marks it placed, and the imported transaction that matches its instrument, side and quantity within five calendar days becomes its fill, at the price and fee the import reports.

docs/DESIGN.md, D-291, with the author's answer of 2026-12-25 on orders filled in parts.