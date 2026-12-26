---
title: The core asks for each order that waits
status: open
firmness: exploratory
tags:
  - execution
  - approvals
semantic_text: The core must ask the owner to approve each intent that waits for their approval, once, with the whole limit order in the text they sign, until the session it would trade in closes or the intent expires, whichever comes first; it must ask nothing when it doesn't know that session, and must release the intent when the owner denies the request or it expires, unless the owner places the fief's orders by hand by then.
rationale: The owner signs the exact order. No agent asks for an approval itself, so none can crowd the owner's list by asking. In manual mode the owner may have placed the order already, so releasing its intent would leave its fills with nothing to book to.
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
  - claim_key: CLAIM-B94D790C7C868344
    claim_text: it must ask nothing when it doesn't know that session, and must release the intent when the owner denies the request or it expires, unless the owner places the fief's orders by hand by then
    role: exception
    status: missing
    span:
      start: 227
      end: 416
    subjects:
      - execution.order_asked
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2f71189c27a88e0cc5a26556cbfb45bd284e6da047ffbad65afdc436fa32c969
logic_claims:
  - CLAIM-6D37DD8E66957D72
  - CLAIM-B94D790C7C868344
id: REQ-execution-order-asked
type: req
---
The core must ask the owner to approve each intent that waits for their approval, once, with the whole limit order in the text they sign, until the session it would trade in closes or the intent expires, whichever comes first; it must ask nothing when it doesn't know that session, and must release the intent when the owner denies the request or it expires, unless the owner places the fief's orders by hand by then.

## Context

The owner signs the exact order. No agent asks for an approval itself, so none can crowd the owner's list by asking. In manual mode the owner may have placed the order already, so releasing its intent would leave its fills with nothing to book to.

## Source

> The kind for an order (approve-each, D-244)

Coordinator session's brief to join the approvals to the fiefs, 2026-12-25; D-244, D-249, D-276.