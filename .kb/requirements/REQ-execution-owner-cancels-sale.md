---
title: The owner cancels an open sale of their own
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
  - decision:D-271
semantic_text: 'The owner can cancel an open sale of their own as an action apart from a kill, also while a kill stands over its fief: what the broker confirms unsold stays with the fief, and an agent''s order named as a sale is refused.'
rationale: A kill leaves the owner's sales working, so the owner needs a way to end one.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, fifth round, after the author approved the wording of D-282, D-286 and D-287, 2026-12-24
  recorded_at: '2026-12-24T07:54:47.619Z'
semantic_inventory:
  - claim_key: CLAIM-3BD8D75E60F0B7C5
    claim_text: 'The owner can cancel an open sale of their own as an action apart from a kill, also while a kill stands over its fief: what the broker confirms unsold stays with the fief, and an agent''s order named as a sale is refused'
    role: exception
    status: missing
    span:
      start: 0
      end: 219
    subjects:
      - execution.owner_cancels_sale
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: eafb1d00f9ef7b47895e3c07cd5957e94b6983876983ae2c2e25d91bffd88d93
logic_claims:
  - CLAIM-3BD8D75E60F0B7C5
id: REQ-execution-owner-cancels-sale
type: req
---
The owner can cancel an open sale of their own as an action apart from a kill, also while a kill stands over its fief: what the broker confirms unsold stays with the fief, and an agent's order named as a sale is refused.

## Context

A kill leaves the owner's sales working, so the owner needs a way to end one.

## Source

> the owner cancels a sale as an action of its own, in an owner session with no passkey.

The author's decision on what a kill spares, 2026-12-24, given in the coordinator session's brief.