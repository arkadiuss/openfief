---
title: An order's request ends with what it asks for
status: open
firmness: exploratory
tags:
  - fiefs
  - approvals
semantic_text: The core must end the request to approve an order in the transaction that releases its intent, whatever releases it, and must end the requests of a fief's orders in the transaction that has the owner place them by hand.
rationale: A request left open counts against how many may be, and an agent that submits and withdraws could then shut out every other fief's orders. In manual mode a request that ends later would release an intent whose order the owner may have placed.
origin:
  kind: agent
  ref: Coordinator session's brief after the review of the approvals of fiefs and orders, 2026-12-25
  recorded_at: '2026-12-25T17:20:57.040Z'
semantic_inventory:
  - claim_key: CLAIM-635331D24BB21E21
    claim_text: The core must end the request to approve an order in the transaction that releases its intent, whatever releases it, and must end the requests of a fief's orders in the transaction that has the owner place them by hand
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 218
    subjects:
      - execution.order_request_end
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4d6c6c2cef1a58ccacc4bbd3343a3202646636ba515c2fbd1be5e8ec15781a25
logic_claims:
  - CLAIM-635331D24BB21E21
id: REQ-execution-order-request-ends
type: req
---
The core must end the request to approve an order in the transaction that releases its intent, whatever releases it, and must end the requests of a fief's orders in the transaction that has the owner place them by hand.

## Context

A request left open counts against how many may be, and an agent that submits and withdraws could then shut out every other fief's orders. In manual mode a request that ends later would release an intent whose order the owner may have placed.

## Source

> Call VoidRequests for out.Released wherever the ledger commits a release, not only in stopOne
>
> End the order requests when the mode becomes manual, and have EndOrder leave a manual fief's intent alone.

Coordinator session's brief after the review of the approvals of fiefs and orders, 2026-12-25; D-244, D-276.