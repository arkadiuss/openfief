---
title: A fief that is approved and not active within seven days is closed.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-239#15
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: A fief that is approved and not active within seven days is closed.
origin:
  kind: import
  ref: design-decisions:D-239#15
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-737D8450903F0824
    claim_text: A fief that is approved and not active within seven days is closed
    role: descriptive
    status: missing
    span:
      start: 0
      end: 66
    subjects:
      - fiefs.approved_lasts_seven_days
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e6646d5e2ae6b53cba7659c51b98bd6b027abb779772237e271c934518a1fe20
logic_claims:
  - CLAIM-737D8450903F0824
id: REQ-decision-d239-15-approved-lasts-seven-days
type: req
---
A fief that is approved and not active within seven days is closed.

## Context

An old signature doesn't open a fief weeks later. From that moment the fief can't be activated, also before it is closed.

## Source

> **approved:** signed and not yet active, as while agents are switched off (D-212). It lasts seven days, as a request does (D-276), and then the fief is closed.

docs/DESIGN.md, D-239.