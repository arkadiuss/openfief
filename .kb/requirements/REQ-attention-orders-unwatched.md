---
title: An account whose orders may be open where the core has no trading connection has an attention item
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
  - decision:D-247
semantic_text: An account with orders that may be open at the broker, and that the core has no trading connection to, has one attention item that says how many they are, until the connection is back or the orders have ended.
rationale: 'Nothing cancels such an order, not even a kill, or books what fills, so only the owner can end it at the broker. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-245, D-247 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a core that starts with trading off while orders are open, 2026-12-26
  recorded_at: '2026-12-26T02:35:05.000Z'
semantic_inventory:
  - claim_key: CLAIM-51A00EDD380F1FB1
    claim_text: An account with orders that may be open at the broker, and that the core has no trading connection to, has one attention item that says how many they are, until the connection is back or the orders have ended
    role: descriptive
    status: missing
    span:
      start: 0
      end: 208
    subjects:
      - attention.orders_unwatched
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 642f970c5d083de3483c875593fefaf359c4075bbe462b2cd26dbea2c3e0148e
logic_claims:
  - CLAIM-51A00EDD380F1FB1
id: REQ-attention-orders-unwatched
type: req
---
An account with orders that may be open at the broker, and that the core has no trading connection to, has one attention item that says how many they are, until the connection is back or the orders have ended.

## Context

Nothing cancels such an order, not even a kill, or books what fills, so only the owner can end it at the broker. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-245, D-247 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a core that starts with trading off while orders are open, 2026-12-26.