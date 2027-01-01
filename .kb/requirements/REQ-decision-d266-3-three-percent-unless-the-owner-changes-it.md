---
title: That sale is priced 3% below the latest quote unless the owner changes the percentage.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-266#3
approved_by: author, 2026-12-31
approval_ref: 'the author''s answer in the session of 2026-12-31: yes, record the rules of agent trading that the approved decisions state as firm, each checked against the code first'
semantic_text: That sale is priced 3% below the latest quote unless the owner changes the percentage.
origin:
  kind: import
  ref: design-decisions:D-266#3
  approved_by: author, 2026-12-31
  recorded_at: '2026-12-31T18:34:17.000Z'
semantic_inventory:
  - claim_key: CLAIM-BAC5265FD7C2A149
    claim_text: That sale is priced 3% below the latest quote unless the owner changes the percentage
    role: exception
    status: ontology_gap
    span:
      start: 0
      end: 85
    subjects:
      - fiefs.three_percent_unless_the_owner_changes_it
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f55b079cbe86c5eed19949f9a8ee17364b961621014e1029bb42aff9208a7980
logic_claims:
  - CLAIM-BAC5265FD7C2A149
id: REQ-decision-d266-3-three-percent-unless-the-owner-changes-it
type: req
---
That sale is priced 3% below the latest quote unless the owner changes the percentage.

## Context

`REQ-decision-d266-1` has the percentage and the limit order, but not the 3%.

## Source

> The sale the owner confirms from a kill or a drawdown item (D-245, D-246) places limit orders, each priced a percentage below the instrument's latest quote (D-243): 3% unless the owner changes it in the dialog.

docs/DESIGN.md, D-266.