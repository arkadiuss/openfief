---
title: An imported transaction is one order's fill
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-291
semantic_text: A transaction of an account's import is the fill of one order at the most, whatever is repeated, interrupted or run at the same time.
rationale: The match is stored under a lock of the account before its fill is booked under the same name.
origin:
  kind: agent
  ref: Coordinator session's answers on matching orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T16:40:07.223Z'
semantic_inventory:
  - claim_key: CLAIM-3AD27F2EEA1F5AF8
    claim_text: A transaction of an account's import is the fill of one order at the most, whatever is repeated, interrupted or run at the same time
    role: descriptive
    status: missing
    span:
      start: 0
      end: 132
    subjects:
      - execution.hand_match_count
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 0350a1adc49faa9754daf8479e2fe748cf5aa3847166840ea01e025cae6f9f51
logic_claims:
  - CLAIM-3AD27F2EEA1F5AF8
id: REQ-execution-hand-once
type: req
---
A transaction of an account's import is the fill of one order at the most, whatever is repeated, interrupted or run at the same time.

## Context

The match is stored under a lock of the account before its fill is booked under the same name.

## Source

> **[D-291]** In manual mode (D-235) the intent keeps its reservation while it waits. The owner marks it placed, and the imported transaction that matches its instrument, side and quantity within five calendar days becomes its fill, at the price and fee the import reports.

docs/DESIGN.md, D-291, with the coordinator session's answers of 2026-12-25.