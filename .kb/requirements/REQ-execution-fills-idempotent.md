---
title: A fill is keyed by the broker's execution ID and a repeated fill changes nothing
status: closed
firmness: exploratory
tags:
  - control-plane
  - decision:D-247
  - decision:D-249
origin:
  kind: agent
  ref: Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23
  recorded_at: '2026-12-23T02:37:56.673Z'
semantic_text: A fill is keyed by the broker's execution ID; a fill reported again under the same execution ID changes nothing.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d29d890c8e131fb9afb7a249eb3171854eb0ef89fe7662f405dbdca069e5aa8e
semantic_inventory:
  - claim_key: CLAIM-44A0BCAA950A187A
    claim_text: A fill is keyed by the broker's execution ID
    role: descriptive
    status: missing
    span:
      start: 0
      end: 44
    subjects:
      - execution.fill_identity
  - claim_key: CLAIM-03B5EFEBC35D0355
    claim_text: a fill reported again under the same execution ID changes nothing
    role: descriptive
    status: missing
    span:
      start: 46
      end: 111
    subjects:
      - execution.fill_identity
logic_claims:
  - CLAIM-44A0BCAA950A187A
  - CLAIM-03B5EFEBC35D0355
rationale: Reason not stated
id: REQ-execution-fills-idempotent
type: req
---
A fill is keyed by the broker's execution ID; a fill reported again under the same execution ID changes nothing.

## Context

The behaviour follows proposal P-25 of docs/proposals/control-plane.md, which is not a decision; the design session ruled on the implementer's questions about it. This requirement is exploratory, records no approval, and stands only until the author decides it, when it is confirmed, changed or closed. Reason not stated beyond the ruling's own text.

## Source

> Fills are keyed by the broker's execution ID, and a repeated fill changes nothing.

Design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23.
