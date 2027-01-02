---
title: A sale takes a fief's own lots of an instrument oldest first, lots of one day in the order the broker filled their buys.
status: open
firmness: exploratory
tags:
  - execution
  - fiefs
semantic_text: A sale takes a fief's own lots of an instrument oldest first, lots of one day in the order the broker filled their buys.
rationale: The key of a lot is the broker's execution ID as text, in which the ID of order 10 comes before that of order 9, so a sale took the wrong lot's cost. The fief's lots keep the time of their fill; the account's ledger keeps none and orders by the key (REQ-ledger-fifo).
origin:
  kind: agent
  ref: docs/DESIGN.md, D-247 and D-249, and the review of alpha.4 on the order of a fief's lots
  recorded_at: '2027-01-01T16:50:43.000Z'
semantic_inventory:
  - claim_key: CLAIM-8FBC55EBA162DFFA
    claim_text: A sale takes a fief's own lots of an instrument oldest first, lots of one day in the order the broker filled their buys
    role: descriptive
    status: missing
    span:
      start: 0
      end: 119
    subjects:
      - FACT-SUBJECT-EXECUTION-FIEF-LOT-ORDER
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: eeb3136392fb73357efdaef1f71067820cc9fbb14b47bdb942b06c853849a66c
logic_claims:
  - CLAIM-8FBC55EBA162DFFA
id: REQ-execution-fief-lots-by-fill-time
type: req
---
A sale takes a fief's own lots of an instrument oldest first, lots of one day in the order the broker filled their buys.

## Context

The key of a lot is the broker's execution ID as text, in which the ID of order 10 comes before that of order 9, so a sale took the wrong lot's cost. The fief's lots keep the time of their fill; the account's ledger keeps none and orders by the key (REQ-ledger-fifo).

## Source

docs/DESIGN.md, D-247 and D-249, and the review of alpha.4 on the order of a fief's lots.