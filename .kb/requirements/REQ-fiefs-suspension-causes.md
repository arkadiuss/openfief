---
title: A breach suspends a fief for a lease breach or a reconciliation mismatch, the mismatch taking precedence
status: open
firmness: exploratory
tags:
  - control-plane
  - proposal:P-24
origin:
  kind: agent
  ref: Proposal P-24 of docs/proposals/control-plane.md, pending the author's decision; design session rulings on cancels, the oversell remainder, the two causes of a suspension and cancel confirmations outside the order's quantity, 2026-12-23
  recorded_at: '2026-12-23T03:27:50.102Z'
semantic_text: A booking that raises past_lease or past_reservation suspends an active fief for a lease breach, and one that raises past_limit, past_order or past_holdings suspends it for a reconciliation mismatch; when one booking raises breaches of both kinds, the reconciliation mismatch takes precedence and the lease breaches stay in the booking.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2191d5b41c7d68cac1cf293efa6dffaaf13ef199522c4014d2d4b57ea6694639
semantic_inventory:
  - claim_key: CLAIM-9768913094B63950
    claim_text: A booking that raises past_lease or past_reservation suspends an active fief for a lease breach, and one that raises past_limit, past_order or past_holdings suspends it for a reconciliation mismatch
    role: descriptive
    status: missing
    span:
      start: 0
      end: 198
    subjects:
      - fiefs.suspension_cause
  - claim_key: CLAIM-F7250A91E035529D
    claim_text: when one booking raises breaches of both kinds, the reconciliation mismatch takes precedence and the lease breaches stay in the booking
    role: condition
    status: ontology_gap
    span:
      start: 200
      end: 335
    subjects:
      - fiefs.suspension_cause
logic_claims:
  - CLAIM-9768913094B63950
  - CLAIM-F7250A91E035529D
rationale: Reason not stated
id: REQ-fiefs-suspension-causes
type: req
---
A booking that raises past_lease or past_reservation suspends an active fief for a lease breach, and one that raises past_limit, past_order or past_holdings suspends it for a reconciliation mismatch; when one booking raises breaches of both kinds, the reconciliation mismatch takes precedence and the lease breaches stay in the booking.

## Context

Reason not stated

## Source

> Two suspension causes. lease_breach covers past_lease and past_reservation. A new reconciliation_mismatch covers past_limit, past_order and past_holdings. When one booking raises both kinds, decide the precedence deterministically, document it and test it.

Design session rulings on cancels, the oversell remainder, the two causes of a suspension and cancel confirmations outside the order's quantity, 2026-12-23, as the coordinator session relayed them.
