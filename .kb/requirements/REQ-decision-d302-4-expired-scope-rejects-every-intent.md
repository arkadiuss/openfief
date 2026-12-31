---
title: Once a fief's scope has expired every intent is rejected, a sale too, while the fief stays active and the orders it already has stay as they are.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-302#4
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: Once a fief's scope has expired every intent is rejected, a sale too, while the fief stays active and the orders it already has stay as they are.
origin:
  kind: import
  ref: design-decisions:D-302#4
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-E3C8354F296A1A6B
    claim_text: Once a fief's scope has expired every intent is rejected, a sale too, while the fief stays active and the orders it already has stay as they are
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 144
    subjects:
      - execution.expired_scope_rejects_every_intent
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 71f696199129375cf09ddd78b0b9021d7a1370644cc46fb04b9feed2754af90f
logic_claims:
  - CLAIM-E3C8354F296A1A6B
id: REQ-decision-d302-4-expired-scope-rejects-every-intent
type: req
---
Once a fief's scope has expired every intent is rejected, a sale too, while the fief stays active and the orders it already has stay as they are.

## Context

The expiry ends the agent's say, not the fief. A later expiry takes the owner's approval.

## Source

> Once the expiry has passed, every intent is rejected, a sale too: the fief stays active, the orders it already has stay as they are, and the owner sets a later expiry as a looser setting (D-265).

docs/DESIGN.md, D-302.