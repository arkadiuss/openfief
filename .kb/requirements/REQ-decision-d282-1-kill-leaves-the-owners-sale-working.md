---
title: A kill cancels the orders that agents' intents became, and leaves the open orders of the owner's own sale working.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-282#1
origin:
  kind: import
  ref: design-decisions:D-282#1
  approved_by: author, 2026-12-24
  recorded_at: '2026-12-24T10:29:56.000Z'
approved_by: author, 2026-12-24
semantic_text: A kill cancels the orders that agents' intents became, and leaves the open orders of the owner's own sale working.
semantic_inventory:
  - claim_key: CLAIM-F66E6491B5A67018
    claim_text: A kill cancels the orders that agents' intents became, and leaves the open orders of the owner's own sale working
    role: descriptive
    status: missing
    span:
      start: 0
      end: 113
    subjects:
      - execution.owner_sale_under_kill
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 59b53d3abc77f5c5ae4261d149206b8f4ac7eff3178beb1c014942bf1a1e997b
logic_claims:
  - CLAIM-F66E6491B5A67018
id: REQ-decision-d282-1-kill-leaves-the-owners-sale-working
type: req
---
A kill cancels the orders that agents' intents became, and leaves the open orders of the owner's own sale working.

## Context

Reason not stated beyond the decision's own text.

## Source

> A kill cancels the orders that agents' intents became. It leaves the open orders of the owner's own sale (D-271) working: the owner confirmed them separately, and cancelling them would put back the risk the owner chose to shed.

docs/DESIGN.md, D-282.