---
title: An approved order isn't sent once its passkey is gone
status: open
firmness: exploratory
tags:
  - execution
  - approvals
  - identity
semantic_text: The core must withdraw an approved order that was never tried when the passkey that signed its approval is removed, must not make the first attempt at an order whose passkey is gone, and must have a removal of that passkey wait while the first attempt is stored.
rationale: D-276 voids what wasn't applied yet. The voiding follows the removal and may fail for a while, so the gateway asks for itself. An order that was tried may be at the broker, so it stands.
origin:
  kind: agent
  ref: Coordinator session's brief to join the approvals to the fiefs, 2026-12-25
  recorded_at: '2026-12-25T15:19:47.802Z'
semantic_inventory:
  - claim_key: CLAIM-AE979CEB85FFEA5B
    claim_text: The core must withdraw an approved order that was never tried when the passkey that signed its approval is removed, must not make the first attempt at an order whose passkey is gone, and must have a removal of that passkey wait while the first attempt is stored
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 261
    subjects:
      - execution.order_approval_void
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: bbea97d426dc0092f41ed1c4963ee358ea96f2b568d919967087bd608166d2c4
logic_claims:
  - CLAIM-AE979CEB85FFEA5B
id: REQ-execution-order-approval-void
type: req
---
The core must withdraw an approved order that was never tried when the passkey that signed its approval is removed, must not make the first attempt at an order whose passkey is gone, and must have a removal of that passkey wait while the first attempt is stored.

## Context

D-276 voids what wasn't applied yet. The voiding follows the removal and may fail for a while, so the gateway asks for itself. An order that was tried may be at the broker, so it stands.

## Source

> a kind whose approval waits before it acts, such as an order approved and not sent yet, needs a voider of its own

Coordinator session's brief to join the approvals to the fiefs, 2026-12-25; D-276.