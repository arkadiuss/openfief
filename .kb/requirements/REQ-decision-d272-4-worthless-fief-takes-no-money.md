---
title: 'A fief whose value is zero takes no money, and a fief''s whole value can''t be taken out: closing is how it gives everything back.'
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-272#4
origin:
  kind: import
  ref: design-decisions:D-272#4
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: 'A fief whose value is zero takes no money, and a fief''s whole value can''t be taken out: closing is how it gives everything back.'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 64af96e2efd8cfcf6578b9ec17fe1b4c8cea0ff28c8aee34ef4dae5e170bf917
semantic_inventory:
  - claim_key: CLAIM-D5AF82CD2A1E781C
    claim_text: 'A fief whose value is zero takes no money, and a fief''s whole value can''t be taken out: closing is how it gives everything back'
    role: normative
    status: missing
    span:
      start: 0
      end: 127
    subjects:
      - fiefs.flow_bounds
logic_claims:
  - CLAIM-D5AF82CD2A1E781C
id: REQ-decision-d272-4-worthless-fief-takes-no-money
type: req
---
A fief whose value is zero takes no money, and a fief's whole value can't be taken out: closing is how it gives everything back.

## Context

Reason not stated beyond the decision's own text.

## Source

> The fall of D-246 is measured per unit, as a fund's is, so that moving money doesn't change it: when gains are swept out, or a lease change or a top-up adds or removes money, the fief's highest value is scaled by the same factor as its value. A sweep is then not a fall, and a top-up is not a new high and can't lift a suspension. A fief whose value is zero takes no money, and a fief's whole value can't be taken out: closing is how it gives everything back.

docs/DESIGN.md, D-272.