---
title: An intent's notional and fee are reserved as soon as the rules allow it, before any approval.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-241#1
origin:
  kind: import
  ref: design-decisions:D-241#1
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T12:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: An intent's notional and fee are reserved as soon as the rules allow it, before any approval.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 71f77c887fc04595772360c71599b586a497c75458cc2453df52826c48a95e44
semantic_inventory:
  - claim_key: CLAIM-E443124045A1281D
    claim_text: An intent's notional and fee are reserved as soon as the rules allow it, before any approval
    role: normative
    status: missing
    span:
      start: 0
      end: 92
    subjects:
      - fiefs.reservation_timing
logic_claims:
  - CLAIM-E443124045A1281D
id: REQ-decision-d241-1-reserved-before-approval
type: req
---
An intent's notional and fee are reserved as soon as the rules allow it, before any approval.

## Context

Reason not stated beyond the decision's own text.

## Source

> The ledger reserves an intent's notional and fee as soon as the rules allow it, before any approval, and releases it on denial, expiry, cancellation or kill, so the owner only ever approves a trade already funded within the lease.

docs/DESIGN.md, D-241.