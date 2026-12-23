---
title: A sale of more units than the fief holds is booked with a past_holdings breach that suspends the fief for a reconciliation mismatch, keeps a pro rata share and records the remainder exactly
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-241
  - decision:D-247
origin:
  kind: agent
  ref: Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23; design session rulings on cancels, the oversell remainder, the two causes of a suspension and cancel confirmations outside the order's quantity, 2026-12-23
  recorded_at: '2026-12-23T03:27:51.834Z'
semantic_text: A sale's fill of more units than the fief holds is booked with a past_holdings breach and suspends the fief for a reconciliation mismatch; the fief gives up only the units and lots it held and leaves the excess unattributed, so its holdings never go negative and it holds no short; the fief's share of the proceeds is the pro rata share of the units it held, computed exactly and rounded once, down, to 8 decimal places, and the fief keeps the whole fee; the unattributed remainder of the units and proceeds is recorded exactly, so the fief's share plus the remainder equals the broker's fill to the last digit.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d8ba868db1a11abf44943ff87b269bc0105773451676091f7db34d6dc99e9c4b
semantic_inventory:
  - claim_key: CLAIM-372B1C10FCE91A57
    claim_text: A sale's fill of more units than the fief holds is booked with a past_holdings breach and suspends the fief for a reconciliation mismatch
    role: descriptive
    status: missing
    span:
      start: 0
      end: 137
    subjects:
      - fiefs.sale_past_holdings
  - claim_key: CLAIM-5C0E846A8FD23035
    claim_text: the fief gives up only the units and lots it held and leaves the excess unattributed, so its holdings never go negative and it holds no short
    role: descriptive
    status: missing
    span:
      start: 139
      end: 280
    subjects:
      - fiefs.sale_past_holdings
  - claim_key: CLAIM-04AC436999BC8A92
    claim_text: the fief's share of the proceeds is the pro rata share of the units it held, computed exactly and rounded once, down, to 8 decimal places, and the fief keeps the whole fee
    role: descriptive
    status: missing
    span:
      start: 282
      end: 453
    subjects:
      - fiefs.sale_past_holdings
  - claim_key: CLAIM-46A249722E6824FB
    claim_text: the unattributed remainder of the units and proceeds is recorded exactly, so the fief's share plus the remainder equals the broker's fill to the last digit
    role: descriptive
    status: missing
    span:
      start: 455
      end: 610
    subjects:
      - fiefs.sale_past_holdings
logic_claims:
  - CLAIM-372B1C10FCE91A57
  - CLAIM-5C0E846A8FD23035
  - CLAIM-04AC436999BC8A92
  - CLAIM-46A249722E6824FB
rationale: Reason not stated
id: REQ-fiefs-sale-past-holdings
type: req
---
A sale's fill of more units than the fief holds is booked with a past_holdings breach and suspends the fief for a reconciliation mismatch; the fief gives up only the units and lots it held and leaves the excess unattributed, so its holdings never go negative and it holds no short; the fief's share of the proceeds is the pro rata share of the units it held, computed exactly and rounded once, down, to 8 decimal places, and the fief keeps the whole fee; the unattributed remainder of the units and proceeds is recorded exactly, so the fief's share plus the remainder equals the broker's fill to the last digit.

## Context

The behaviour follows proposal P-25 of docs/proposals/control-plane.md, which is not a decision; the design session ruled on the implementer's questions about it. This requirement is exploratory, records no approval, and stands only until the author decides it, when it is confirmed, changed or closed. Reason not stated beyond the ruling's own text.

## Source

> A sale of more than the fief holds is booked, with a past_holdings breach, and suspends the fief. In the fief, consume its units and lots up to what it held and leave the excess unattributed. The fief's holdings never go negative: no shorts, per P-11(d).

Design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23.

> Oversell remainder. Keep the pro rata attribution, rounded down, with the whole fee kept in the fief. Record the unattributed remainder exactly, so the fief's share plus the remainder equals the broker's fill to the last digit. Round once, at stated places and mode, per REQ-kernel-decimal-quotient.

Design session rulings on cancels, the oversell remainder, the two causes of a suspension and cancel confirmations outside the order's quantity, 2026-12-23, as the coordinator session relayed them.
