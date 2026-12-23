---
title: When an account gains a connection, the move out of manual is refused while any intent or any order of the owner's own sale still waits, since only the owner knows which were placed by hand.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-269#2
origin:
  kind: import
  ref: design-decisions:D-269#2
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: When an account gains a connection, the move out of manual is refused while any intent or any order of the owner's own sale still waits, since only the owner knows which were placed by hand.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e041ada477a2fb9a607f535293c526d290fe2b4356e2c5d7e9f16710da5f1a2b
semantic_inventory:
  - claim_key: CLAIM-ED78D82BAD94B9AB
    claim_text: When an account gains a connection, the move out of manual is refused while any intent or any order of the owner's own sale still waits, since only the owner knows which were placed by hand
    role: condition
    status: missing
    span:
      start: 0
      end: 189
    subjects:
      - execution.leaving_manual
logic_claims:
  - CLAIM-ED78D82BAD94B9AB
id: REQ-decision-d269-2-leaving-manual-waits-for-hand-placed-orders
type: req
---
When an account gains a connection, the move out of manual is refused while any intent or any order of the owner's own sale still waits, since only the owner knows which were placed by hand.

## Context

Reason not stated beyond the decision's own text.

## Source

> The account decides which modes a fief can have: manual only on an account with no trading connection, approve-each and autotrade only on an account with one, and draft-only on either. When an account gains a connection, the move out of manual is refused while any intent or any order of the owner's own sale still waits, since only the owner knows which were placed by hand.

docs/DESIGN.md, D-269.