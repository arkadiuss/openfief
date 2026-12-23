---
title: A fill that arrives before a revoked fief's order is cancelled is still booked.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-239#9
origin:
  kind: import
  ref: design-decisions:D-239#9
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T12:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: A fill that arrives before a revoked fief's order is cancelled is still booked.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f83d80cfabe1ad441015251c20330837783a29d9295d0aa86e5f286eb9041852
semantic_inventory:
  - claim_key: CLAIM-B16D97F3C8558C94
    claim_text: A fill that arrives before a revoked fief's order is cancelled is still booked
    role: normative
    status: missing
    span:
      start: 0
      end: 78
    subjects:
      - fiefs.revoked_fill
logic_claims:
  - CLAIM-B16D97F3C8558C94
id: REQ-decision-d239-9-revoked-fief-books-a-fill-that-arrives-first
type: req
---
A fill that arrives before a revoked fief's order is cancelled is still booked.

## Context

Reason not stated beyond the decision's own text.

## Source

> Working orders are cancelled, a fill that arrives first is still booked, and once the broker has confirmed every order done the remaining holdings pass to the owner, outside any fief.

docs/DESIGN.md, D-239.