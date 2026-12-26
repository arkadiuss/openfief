---
title: A matched transaction is booked from what was stored with the match
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-291
semantic_text: The fill of a matched transaction is booked from what the import said when it was matched, at its total, whatever became of the import since.
rationale: A crash between the match and the booking, followed by an import that lost the transaction, would otherwise leave the reservation held for good. The total keeps the cost exact where a price by the unit has no end.
origin:
  kind: agent
  ref: Coordinator session's review of the matching of orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T21:12:50.000Z'
semantic_inventory:
  - claim_key: CLAIM-48B466FD85B29F1A
    claim_text: The fill of a matched transaction is booked from what the import said when it was matched, at its total, whatever became of the import since
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 140
    subjects:
      - execution.hand_fill_source
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 1a51a4c85b60a5989ab7726814ab63e5204f987b9b393657dd54cdf1d59f340d
logic_claims:
  - CLAIM-48B466FD85B29F1A
id: REQ-execution-hand-stored
type: req
---
The fill of a matched transaction is booked from what the import said when it was matched, at its total, whatever became of the import since.

## Context

A crash between the match and the booking, followed by an import that lost the transaction, would otherwise leave the reservation held for good. The total keeps the cost exact where a price by the unit has no end.

## Source

> **[D-291]** In manual mode (D-235) the intent keeps its reservation while it waits. The owner marks it placed, and the imported transaction that matches its instrument, side and quantity within five calendar days becomes its fill, at the price and fee the import reports.

docs/DESIGN.md, D-291, with the coordinator session's review of 2026-12-25.