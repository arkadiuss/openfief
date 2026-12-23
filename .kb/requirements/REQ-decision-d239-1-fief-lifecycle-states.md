---
title: A fief is proposed, approved, active, suspended, revoked or closed, and moves between these states only as D-239's diagram draws.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-239#1
origin:
  kind: import
  ref: design-decisions:D-239#1
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T12:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: A fief is proposed, approved, active, suspended, revoked or closed, and moves between these states only as D-239's diagram draws.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 13206627cf10a6b57aeaa04a4f3f4f266dd22a705678720d8040b08eed775f7d
semantic_inventory:
  - claim_key: CLAIM-C652E3362024D13B
    claim_text: A fief is proposed, approved, active, suspended, revoked or closed, and moves between these states only as D-239's diagram draws
    role: descriptive
    status: missing
    span:
      start: 0
      end: 128
logic_claims:
  - CLAIM-C652E3362024D13B
id: REQ-decision-d239-1-fief-lifecycle-states
type: req
---
A fief is proposed, approved, active, suspended, revoked or closed, and moves between these states only as D-239's diagram draws.

## Context

Reason not stated beyond the decision's own text.

## Source

> proposed --> approved: owner approves; proposed --> closed: rejected or withdrawn; approved --> active: scope set, lease opened in the budget ledger; approved --> closed: not activated before expiry; active --> suspended; suspended --> active: owner re-approves; active --> revoked: owner revokes; suspended --> revoked: owner revokes; active --> closed; suspended --> closed

docs/DESIGN.md, D-239.