---
title: A sale of more units than the fief holds is booked with a past_holdings breach that suspends the fief, whose holdings never go negative
status: open
firmness: exploratory
tags:
  - control-plane
  - proposal:P-25
origin:
  kind: agent
  ref: Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23
  recorded_at: '2026-12-23T02:37:54.629Z'
semantic_text: A sale's fill of more units than the fief holds is booked with a past_holdings breach and suspends the fief; the fief gives up only the units and lots it held and leaves the excess unattributed, so its holdings never go negative and it holds no short.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e8b50864b2eaaab036a26a65836d7f508b3b2f21e7b90e9270117df4bcba9206
semantic_inventory:
  - claim_key: CLAIM-9C2A280A37AD1769
    claim_text: A sale's fill of more units than the fief holds is booked with a past_holdings breach and suspends the fief
    role: descriptive
    status: missing
    span:
      start: 0
      end: 107
    subjects:
      - fiefs.sale_past_holdings
  - claim_key: CLAIM-5C0E846A8FD23035
    claim_text: the fief gives up only the units and lots it held and leaves the excess unattributed, so its holdings never go negative and it holds no short
    role: descriptive
    status: missing
    span:
      start: 109
      end: 250
    subjects:
      - fiefs.sale_past_holdings
logic_claims:
  - CLAIM-9C2A280A37AD1769
  - CLAIM-5C0E846A8FD23035
rationale: Reason not stated
id: REQ-fiefs-sale-past-holdings
type: req
---
A sale's fill of more units than the fief holds is booked with a past_holdings breach and suspends the fief; the fief gives up only the units and lots it held and leaves the excess unattributed, so its holdings never go negative and it holds no short.

## Context

The behaviour follows proposal P-25 of docs/proposals/control-plane.md, which is not a decision; the design session ruled on the implementer's questions about it. This requirement is exploratory, records no approval, and stands only until the author decides it, when it is confirmed, changed or closed. Reason not stated beyond the ruling's own text.

## Source

> A sale of more than the fief holds is booked, with a past_holdings breach, and suspends the fief. In the fief, consume its units and lots up to what it held and leave the excess unattributed. The fief's holdings never go negative: no shorts, per P-11(d).

Design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23.
