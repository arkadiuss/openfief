---
title: A question about a held transaction outlives its intent
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-291
semantic_text: While a transaction is held for an intent only the owner or a halt ends the intent, and the owner's yes books the fill to the fief even after the intent has ended.
rationale: An agent that withdraws its intent would otherwise turn its fief's trade into the owner's own.
origin:
  kind: agent
  ref: Coordinator session's review of the matching of orders placed by hand, 2026-12-25
  recorded_at: '2026-12-25T21:12:58.795Z'
semantic_inventory:
  - claim_key: CLAIM-D2D96335EDA01A6B
    claim_text: While a transaction is held for an intent only the owner or a halt ends the intent, and the owner's yes books the fill to the fief even after the intent has ended
    role: descriptive
    status: missing
    span:
      start: 0
      end: 162
    subjects:
      - execution.hand_open_question
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 23c3fcb90fb5b84bd61d2a684e5df5eead744eff78d750013c4521d86e730695
logic_claims:
  - CLAIM-D2D96335EDA01A6B
id: REQ-execution-hand-question
type: req
---
While a transaction is held for an intent only the owner or a halt ends the intent, and the owner's yes books the fill to the fief even after the intent has ended.

## Context

An agent that withdraws its intent would otherwise turn its fief's trade into the owner's own.

## Source

> **[D-291]** In manual mode (D-235) the intent keeps its reservation while it waits. The owner marks it placed, and the imported transaction that matches its instrument, side and quantity within five calendar days becomes its fill, at the price and fee the import reports.
>
> A transaction that matches no waiting intent is the owner's own trade, booked outside any fief; it suspends a fief only by leaving it short (D-281). The owner can cancel a waiting intent, which releases its reservation.

docs/DESIGN.md, D-291, with the coordinator session's review of 2026-12-25.