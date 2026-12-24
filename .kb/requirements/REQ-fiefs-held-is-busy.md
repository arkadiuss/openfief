---
title: A fief held by another change is busy, not lost
status: open
firmness: exploratory
tags:
  - fiefs
  - approvals
semantic_text: When another change still holds a fief three seconds after its approval began to be taken, the core must stop waiting, say that the fief is busy, and leave the request open.
rationale: The wait for a lock was as long as the time the approvals give a taker, so the taker was always cut off first and the owner was told nothing but a failure.
origin:
  kind: agent
  ref: Coordinator session's brief after the security review of the fief approvals, 2026-12-24
  recorded_at: '2026-12-24T17:03:34.015Z'
semantic_inventory:
  - claim_key: CLAIM-38780A94C1033EEC
    claim_text: When another change still holds a fief three seconds after its approval began to be taken, the core must stop waiting, say that the fief is busy, and leave the request open
    role: condition
    status: missing
    span:
      start: 0
      end: 172
    subjects:
      - fiefs.held_at_approval
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d0f97976dc49b33fc5eed1f4972e1b8ef3cbe199713c6cdef8ebf9b3f688e2b3
logic_claims:
  - CLAIM-38780A94C1033EEC
id: REQ-fiefs-held-is-busy
type: req
---
When another change still holds a fief three seconds after its approval began to be taken, the core must stop waiting, say that the fief is busy, and leave the request open.

## Context

The wait for a lock was as long as the time the approvals give a taker, so the taker was always cut off first and the owner was told nothing but a failure.

## Source

> A lock wait of about 3 s in the taker

Coordinator session's brief after the security review of the fief approvals, 2026-12-24.