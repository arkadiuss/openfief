---
title: A version of an agent that asks for more than it was granted waits for its grant.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-307#3
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: A version of an agent that asks for more than it was granted waits for its grant.
origin:
  kind: import
  ref: design-decisions:D-307#3
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-6298DEE91947BF57
    claim_text: A version of an agent that asks for more than it was granted waits for its grant
    role: descriptive
    status: missing
    span:
      start: 0
      end: 80
    subjects:
      - fiefs.version_that_asks_for_more_waits
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 04f17dab4ecb2a130ce0cf48b863e8095ec2211bb64c139b701304a543d4b324
logic_claims:
  - CLAIM-6298DEE91947BF57
id: REQ-decision-d307-3-version-that-asks-for-more-waits
type: req
---
A version of an agent that asks for more than it was granted waits for its grant.

## Context

It is D-16's rule for every plugin. Until the grant the old version counts, and no upgrade is told. Skip it if D-16's records are enough for you.

## Source

> The upgrade itself stays the owner's own act (D-47), a version that asks for more waits for its grant (D-16), and a version trades beyond draft-only mode only once it has passed the agent eval (D-256).

docs/DESIGN.md, D-307.