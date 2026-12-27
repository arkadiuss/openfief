---
title: An approved order isn't sent once its passkey is gone
status: open
firmness: exploratory
tags:
  - execution
  - approvals
  - identity
semantic_text: The core must withdraw an approved order that was never tried when the passkey that signed its approval is removed, must not make the first attempt at an order whose passkey is gone, and must have a removal of that passkey wait while the first attempt is stored; the audit entry of an order it withdraws must name whether the passkey was removed or the owner took the approval back.
rationale: D-276 voids what wasn't applied yet. The voiding follows the removal and may fail for a while, so the gateway asks for itself. An order that was tried may be at the broker, so it stands.
origin:
  kind: agent
  ref: Author decision D-276 in section 4 of docs/DESIGN.md, with the coordinator session's fixes after the review of the agent's service, 2026-12-27
  recorded_at: '2026-12-27T08:55:08.000Z'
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
  - claim_key: CLAIM-5268F37CF4CA0107
    claim_text: the audit entry of an order it withdraws must name whether the passkey was removed or the owner took the approval back
    role: normative
    status: ontology_gap
    span:
      start: 263
      end: 381
    subjects:
      - execution.order_approval_void
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: fa46a80b02c9898c5a0f306583f7e737c4bb15fcd21e87ee1170202f5558bbc1
logic_claims:
  - CLAIM-AE979CEB85FFEA5B
  - CLAIM-5268F37CF4CA0107
id: REQ-execution-order-approval-void
type: req
---
The core must withdraw an approved order that was never tried when the passkey that signed its approval is removed, must not make the first attempt at an order whose passkey is gone, and must have a removal of that passkey wait while the first attempt is stored; the audit entry of an order it withdraws must name whether the passkey was removed or the owner took the approval back.

## Context

D-276 voids what wasn't applied yet. The voiding follows the removal and may fail for a while, so the gateway asks for itself. An order that was tried may be at the broker, so it stands.

## Source

Author decision D-276 in section 4 of docs/DESIGN.md, with the coordinator session's fixes after the review of the agent's service, 2026-12-27.