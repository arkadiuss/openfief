---
title: A change of a fief is made only as it was signed
status: open
firmness: exploratory
tags:
  - fiefs
  - approvals
semantic_text: When the owner's approval of a new fief, a lease change or a more autonomous mode is taken, the core must work the change out again from what is stored, and make it only if it is the one the owner signed, in the transaction that uses the approval up.
rationale: Between the request and the signature the lease, the mode, the account or the thesis can change. The signature covers the change the owner read, not another one that has the same target.
origin:
  kind: agent
  ref: Coordinator session's brief for the first kinds of approval, 2026-12-24
  recorded_at: '2026-12-24T14:35:41.511Z'
semantic_inventory:
  - claim_key: CLAIM-75F362987C80E387
    claim_text: When the owner's approval of a new fief, a lease change or a more autonomous mode is taken, the core must work the change out again from what is stored, and make it only if it is the one the owner signed, in the transaction that uses the approval up
    role: condition
    status: missing
    span:
      start: 0
      end: 249
    subjects:
      - fiefs.asked_change
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ad49ee903a2a3f67ca5b1580c25c3bc6e62f8b6ecfa8eec31283f355ccee5718
logic_claims:
  - CLAIM-75F362987C80E387
id: REQ-fiefs-asked-change-exact
type: req
---
When the owner's approval of a new fief, a lease change or a more autonomous mode is taken, the core must work the change out again from what is stored, and make it only if it is the one the owner signed, in the transaction that uses the approval up.

## Context

Between the request and the signature the lease, the mode, the account or the thesis can change. The signature covers the change the owner read, not another one that has the same target.

## Source

> a request is made for the exact content
>
> taking the approval applies it in the fiefs context once, in the same transaction as far as today's contract for takers allows

Coordinator session's brief for the first kinds of approval, 2026-12-24.