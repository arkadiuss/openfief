---
title: A price band compares an intent's limit price with the instrument's latest quote.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-243#1
origin:
  kind: import
  ref: design-decisions:D-243#1
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T12:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: A price band compares an intent's limit price with the instrument's latest quote.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e5a39d5ca2413b9d336b7fffe2bd07cfd7c205296774d77fa1d8f424b1660513
semantic_inventory:
  - claim_key: CLAIM-643C696D303354F2
    claim_text: A price band compares an intent's limit price with the instrument's latest quote
    role: descriptive
    status: missing
    span:
      start: 0
      end: 80
logic_claims:
  - CLAIM-643C696D303354F2
id: REQ-decision-d243-1-price-band-measures-from-the-latest-quote
type: req
---
A price band compares an intent's limit price with the instrument's latest quote.

## Context

Reason not stated beyond the decision's own text.

## Source

> A price band compares an intent's limit price with the latest quote from the owner's own market-data connector (D-22), delayed where that is what the connector serves.

docs/DESIGN.md, D-243.