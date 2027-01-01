---
title: 'Revoking a fief takes the owner''s passkey: a signature bound to exactly that fief, used once.'
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-239#16
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: 'Revoking a fief takes the owner''s passkey: a signature bound to exactly that fief, used once.'
origin:
  kind: import
  ref: design-decisions:D-239#16
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-01CFE1EF1BA3F69D
    claim_text: 'Revoking a fief takes the owner''s passkey: a signature bound to exactly that fief, used once'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 92
    subjects:
      - fiefs.revoking_takes_the_owners_passkey
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 002da8a940b1203a3b96f61f030019e5d35bfce94a264494c0843a2ba4810414
logic_claims:
  - CLAIM-01CFE1EF1BA3F69D
id: REQ-decision-d239-16-revoking-takes-the-owners-passkey
type: req
---
Revoking a fief takes the owner's passkey: a signature bound to exactly that fief, used once.

## Context

A stolen session alone can't revoke. The signature is kept with the fief, so it can be verified later.

## Source

> Revoking takes the owner's passkey: a signature bound to exactly that fief, used once.

docs/DESIGN.md, D-239.