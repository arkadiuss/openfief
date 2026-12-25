---
title: A change of a fief is made only as it was signed
status: open
firmness: exploratory
tags:
  - fiefs
  - approvals
semantic_text: When the owner's approval of a new fief, a lease change, a more autonomous mode or a looser rule set is taken, the core must work the change out again from what is stored, and make it only if it is the one the owner signed, in the transaction that uses the approval up.
rationale: Between the request and the signature the lease, the mode, the account, the rules or the thesis can change. The signature covers the change the owner read, not another one that has the same target.
origin:
  kind: agent
  ref: Coordinator session's brief for the first kinds of approval, 2026-12-24
  recorded_at: '2026-12-24T14:35:41.511Z'
semantic_inventory:
  - claim_key: CLAIM-936D921C5A4FF361
    claim_text: When the owner's approval of a new fief, a lease change, a more autonomous mode or a looser rule set is taken, the core must work the change out again from what is stored, and make it only if it is the one the owner signed, in the transaction that uses the approval up
    role: condition
    status: missing
    span:
      start: 0
      end: 268
    subjects:
      - fiefs.asked_change
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: eeb9c2f1b44ebd6d0cce03f0242c5e2d654f9ffaff6cf0f7a34554473ff0d7ed
logic_claims:
  - CLAIM-936D921C5A4FF361
id: REQ-fiefs-asked-change-exact
type: req
---
When the owner's approval of a new fief, a lease change, a more autonomous mode or a looser rule set is taken, the core must work the change out again from what is stored, and make it only if it is the one the owner signed, in the transaction that uses the approval up.

## Context

Between the request and the signature the lease, the mode, the account, the rules or the thesis can change. The signature covers the change the owner read, not another one that has the same target.

## Source

> a request is made for the exact content
>
> taking the approval applies it in the fiefs context once, in the same transaction as far as today's contract for takers allows

Coordinator session's brief for the first kinds of approval, 2026-12-24.