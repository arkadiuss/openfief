---
title: A match outlives a change of the import
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-291
semantic_text: A transaction matched to an order placed by hand stays its fill when the import says something else of it later or loses it, and the owner is told.
rationale: A fill that was booked is never taken back, and matching anew could book the same trade for another order.
origin:
  kind: agent
  ref: Coordinator session's answers on matching orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T16:40:01.711Z'
semantic_inventory:
  - claim_key: CLAIM-30E245EE3D112913
    claim_text: A transaction matched to an order placed by hand stays its fill when the import says something else of it later or loses it, and the owner is told
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 146
    subjects:
      - execution.hand_import_change
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6decf69808f79f9361a98b5fffc0049a792a98e43be96dc169cae43a76fdb930
logic_claims:
  - CLAIM-30E245EE3D112913
id: REQ-execution-hand-import-changed
type: req
---
A transaction matched to an order placed by hand stays its fill when the import says something else of it later or loses it, and the owner is told.

## Context

A fill that was booked is never taken back, and matching anew could book the same trade for another order.

## Source

> **[D-291]** In manual mode (D-235) the intent keeps its reservation while it waits. The owner marks it placed, and the imported transaction that matches its instrument, side and quantity within five calendar days becomes its fill, at the price and fee the import reports.

docs/DESIGN.md, D-291, with the coordinator session's answers of 2026-12-25.