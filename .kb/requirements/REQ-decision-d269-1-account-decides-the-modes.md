---
title: 'The account decides which modes a fief can have: manual only on an account with no trading connection, approve-each and autotrade only on an account with one, and draft-only on either.'
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-269#1
origin:
  kind: import
  ref: design-decisions:D-269#1
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: 'The account decides which modes a fief can have: manual only on an account with no trading connection, approve-each and autotrade only on an account with one, and draft-only on either.'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2da3fc400383bed127290ec433deab99f744d4ce2f35775190e9a8a21ac85428
semantic_inventory:
  - claim_key: CLAIM-579BDB62FB2CD2B1
    claim_text: 'The account decides which modes a fief can have: manual only on an account with no trading connection, approve-each and autotrade only on an account with one, and draft-only on either'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 183
    subjects:
      - fiefs.mode_by_account
logic_claims:
  - CLAIM-579BDB62FB2CD2B1
id: REQ-decision-d269-1-account-decides-the-modes
type: req
---
The account decides which modes a fief can have: manual only on an account with no trading connection, approve-each and autotrade only on an account with one, and draft-only on either.

## Context

Reason not stated beyond the decision's own text.

## Source

> The account decides which modes a fief can have: manual only on an account with no trading connection, approve-each and autotrade only on an account with one, and draft-only on either. When an account gains a connection, the move out of manual is refused while any intent or any order of the owner's own sale still waits, since only the owner knows which were placed by hand.

docs/DESIGN.md, D-269.