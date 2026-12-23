---
title: An intent is submitted, rejected, reserved, awaiting the owner, routed or released, and moves between these states only as D-249's diagram draws.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-249#1
origin:
  kind: import
  ref: design-decisions:D-249#1
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T12:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: An intent is submitted, rejected, reserved, awaiting the owner, routed or released, and moves between these states only as D-249's diagram draws.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7751863feaf7f1b9ab16722f05afd8968baf5f61ff4e69e4e9df7ed69b2bbb8f
semantic_inventory:
  - claim_key: CLAIM-C55119D2D562725D
    claim_text: An intent is submitted, rejected, reserved, awaiting the owner, routed or released, and moves between these states only as D-249's diagram draws
    role: descriptive
    status: missing
    span:
      start: 0
      end: 144
logic_claims:
  - CLAIM-C55119D2D562725D
id: REQ-decision-d249-1-intent-lifecycle
type: req
---
An intent is submitted, rejected, reserved, awaiting the owner, routed or released, and moves between these states only as D-249's diagram draws.

## Context

Reason not stated beyond the decision's own text.

## Source

> submitted --> rejected; submitted --> reserved: rules allow and the reservation succeeds; reserved --> awaiting: approve-each or manual mode; reserved --> routed: autotrade mode; reserved --> released: killed or expired before routing; awaiting --> routed: approved with passkey, or placed by hand; awaiting --> released: denied, expired or killed; routed --> released: broker rejects

docs/DESIGN.md, D-249.