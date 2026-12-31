---
title: A version of an agent trades beyond draft-only mode only once it has passed the agent eval.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-307#4
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: A version of an agent trades beyond draft-only mode only once it has passed the agent eval.
origin:
  kind: import
  ref: design-decisions:D-307#4
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-31F169337EC5D00E
    claim_text: A version of an agent trades beyond draft-only mode only once it has passed the agent eval
    role: descriptive
    status: missing
    span:
      start: 0
      end: 90
    subjects:
      - fiefs.beyond_draft_only_after_the_eval
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7bf3568a01e84347fb7b9370bd2c8c4b1c2bfd94963cb086cda0f422313f9948
logic_claims:
  - CLAIM-31F169337EC5D00E
id: REQ-decision-d307-4-beyond-draft-only-after-the-eval
type: req
---
A version of an agent trades beyond draft-only mode only once it has passed the agent eval.

## Context

It holds for a new mode, a new approval, each intent and each order not yet sent. D-256 lets the scripted agent trade at the simulated broker without one. The owner's own sale needs no eval.

## Source

> The upgrade itself stays the owner's own act (D-47), a version that asks for more waits for its grant (D-16), and a version trades beyond draft-only mode only once it has passed the agent eval (D-256).

docs/DESIGN.md, D-307.