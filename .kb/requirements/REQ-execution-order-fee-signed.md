---
title: The owner signs the fee set aside for an order
status: open
firmness: exploratory
tags:
  - fiefs
  - approvals
semantic_text: The content of the approval of an order must hold the fee reserved for it, and the built-in UI must show it and say that the broker may charge another.
rationale: The agent names the largest fee it expects and the core reserves it, so without it two orders that take very different amounts out of the lease would read the same.
origin:
  kind: agent
  ref: Coordinator session's brief after the review of the approvals of fiefs and orders, 2026-12-25
  recorded_at: '2026-12-25T17:21:19.749Z'
semantic_inventory:
  - claim_key: CLAIM-0F4D2587EDCC8E30
    claim_text: The content of the approval of an order must hold the fee reserved for it
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 73
    subjects:
      - execution.order_fee_signed
  - claim_key: CLAIM-47A03D4A945414F4
    claim_text: the built-in UI must show it and say that the broker may charge another
    role: normative
    status: ontology_gap
    span:
      start: 79
      end: 150
    subjects:
      - execution.order_fee_signed
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 46e885fa79c3a39648786a63271681759519c4fd05b8b73f65a747fad9333106
logic_claims:
  - CLAIM-0F4D2587EDCC8E30
  - CLAIM-47A03D4A945414F4
id: REQ-execution-order-fee-signed
type: req
---
The content of the approval of an order must hold the fee reserved for it, and the built-in UI must show it and say that the broker may charge another.

## Context

The agent names the largest fee it expects and the core reserves it, so without it two orders that take very different amounts out of the lease would read the same.

## Source

> Put the fee reserved for the order in approvals.Order as a signed field and on the page, saying the broker may charge another.

Coordinator session's brief after the review of the approvals of fiefs and orders, 2026-12-25; D-241, D-244.