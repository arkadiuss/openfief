---
title: An intent and its order move only along P-25's edges and every other transition is refused with a typed error
status: open
firmness: exploratory
semantic_text: An intent and its order move only along the edges of P-25's two machines, the intent's until it is routed or its reservation released and the order's from the broker's answer until its fills are reconciled, and every other transition is refused with a typed transition error; a kill or expiry releases an unrouted reservation outright and cancels a routed or working order, releasing only what the broker confirms unfilled; a rejection carries a deny, a reservation an allow or needs-approval naming it, and an intent whose policy needs the owner is never auto-approved.
tags:
  - control-plane
  - proposal:P-25
origin:
  kind: agent
  ref: Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25, 2026-12-23
  recorded_at: '2026-12-23T01:36:37.454Z'
semantic_inventory:
  - claim_key: CLAIM-082C00DA69A06C38
    claim_text: An intent and its order move only along the edges of P-25's two machines, the intent's until it is routed or its reservation released and the order's from the broker's answer until its fills are reconciled, and every other transition is refused with a typed transition error
    role: descriptive
    status: missing
    span:
      start: 0
      end: 274
    subjects:
      - execution.intent_lifecycle
  - claim_key: CLAIM-EC5F95E848188E5F
    claim_text: a kill or expiry releases an unrouted reservation outright and cancels a routed or working order, releasing only what the broker confirms unfilled
    role: descriptive
    status: missing
    span:
      start: 276
      end: 422
    subjects:
      - execution.intent_lifecycle
  - claim_key: CLAIM-87F5AB9C59C4F577
    claim_text: a rejection carries a deny, a reservation an allow or needs-approval naming it, and an intent whose policy needs the owner is never auto-approved
    role: descriptive
    status: missing
    span:
      start: 424
      end: 569
    subjects:
      - execution.intent_lifecycle
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d1fdc5c32481993ca5dc6f7befbae3617ba7f5a009db03f5ad46fc0c03276f6e
logic_claims:
  - CLAIM-082C00DA69A06C38
  - CLAIM-EC5F95E848188E5F
  - CLAIM-87F5AB9C59C4F577
id: REQ-execution-lifecycle
type: req
---
An intent and its order move only along the edges of P-25's two machines, the intent's until it is routed or its reservation released and the order's from the broker's answer until its fills are reconciled, and every other transition is refused with a typed transition error; a kill or expiry releases an unrouted reservation outright and cancels a routed or working order, releasing only what the broker confirms unfilled; a rejection carries a deny, a reservation an allow or needs-approval naming it, and an intent whose policy needs the owner is never auto-approved.

## Context

The behaviour follows proposal P-25 of docs/proposals/control-plane.md, which is not a decision; the design session answered the implementer's questions on it and is updating it. This requirement is exploratory, records no approval, and stands only until the author decides it, when it is confirmed, changed or closed. Reason not stated beyond the proposal's own text.

## Source

> P-25 gains two edges: reserved → released (killed or expired before routing), and routed → cancelled (kill or expiry, with the cancel confirmed before the broker accepted).
>
> Split P-25 into two machines, linked by the order: the intent's (submitted, rejected, reserved, awaiting, released, routed) and the order's (working, partial, filled, cancelled, then committed and reconciled).

Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25, 2026-12-23.