---
title: The core asks for each order that waits
status: open
firmness: exploratory
tags:
  - execution
  - approvals
semantic_text: The core must ask the owner to approve each intent that waits for their approval, once, with the whole limit order in the text they sign, until the session it would trade in closes or the intent expires, whichever comes first; it must ask nothing when it doesn't know that session, and must release the intent when the owner denies the request or it expires.
rationale: The owner signs the exact order. No agent asks for an approval itself, so none can crowd the owner's list by asking.
origin:
  kind: agent
  ref: Coordinator session's brief to join the approvals to the fiefs, 2026-12-25
  recorded_at: '2026-12-25T15:19:32.694Z'
semantic_inventory:
  - claim_key: CLAIM-6D37DD8E66957D72
    claim_text: The core must ask the owner to approve each intent that waits for their approval, once, with the whole limit order in the text they sign, until the session it would trade in closes or the intent expires, whichever comes first
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 225
    subjects:
      - execution.order_asked
  - claim_key: CLAIM-94EEDA96ADA1A30D
    claim_text: it must ask nothing when it doesn't know that session, and must release the intent when the owner denies the request or it expires
    role: normative
    status: ontology_gap
    span:
      start: 227
      end: 357
    subjects:
      - execution.order_asked
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 9b88857be0e542dbcf1ac9151913b3bc842de47c133e2170b395e6233796f502
logic_claims:
  - CLAIM-6D37DD8E66957D72
  - CLAIM-94EEDA96ADA1A30D
id: REQ-execution-order-asked
type: req
---
The core must ask the owner to approve each intent that waits for their approval, once, with the whole limit order in the text they sign, until the session it would trade in closes or the intent expires, whichever comes first; it must ask nothing when it doesn't know that session, and must release the intent when the owner denies the request or it expires.

## Context

The owner signs the exact order. No agent asks for an approval itself, so none can crowd the owner's list by asking.

## Source

> The kind for an order (approve-each, D-244)

Coordinator session's brief to join the approvals to the fiefs, 2026-12-25; D-244, D-249, D-276.