---
title: A total rounded to the minor unit is within the limit
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-291
semantic_text: The total of an imported transaction is past a limit only if it is past the limit times the units rounded to the currency's minor unit in the order's favor.
rationale: Institutions charge whole grosze, so a purchase filled exactly at its limit can cost a part of a grosz more. A buy reserves the rounded amount too.
origin:
  kind: agent
  ref: Coordinator session's review of the matching of orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T21:13:15.523Z'
semantic_inventory:
  - claim_key: CLAIM-FCFB665CA5D784C9
    claim_text: The total of an imported transaction is past a limit only if it is past the limit times the units rounded to the currency's minor unit in the order's favor
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 155
    subjects:
      - execution.hand_rounded_total
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 84bb69292ab6b854f84b782d5016b2b8c2203c396017cad8b03b6171a4cbe38e
logic_claims:
  - CLAIM-FCFB665CA5D784C9
id: REQ-execution-hand-rounding
type: req
---
The total of an imported transaction is past a limit only if it is past the limit times the units rounded to the currency's minor unit in the order's favor.

## Context

Institutions charge whole grosze, so a purchase filled exactly at its limit can cost a part of a grosz more. A buy reserves the rounded amount too.

## Source

> **[D-291]** In manual mode (D-235) the intent keeps its reservation while it waits. The owner marks it placed, and the imported transaction that matches its instrument, side and quantity within five calendar days becomes its fill, at the price and fee the import reports.

docs/DESIGN.md, D-291, with the coordinator session's review of 2026-12-25.