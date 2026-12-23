---
title: When gains are swept out, or a lease change or a top-up adds or removes money, the fief's highest value is scaled by the same factor as its value.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-272#2
origin:
  kind: import
  ref: design-decisions:D-272#2
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: When gains are swept out, or a lease change or a top-up adds or removes money, the fief's highest value is scaled by the same factor as its value.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b4a7925cb33be377abcc34b490c75228daa8bf83ffc6fe1f72b2cffc564b11cb
semantic_inventory:
  - claim_key: CLAIM-49201F9C0050AE4C
    claim_text: When gains are swept out, or a lease change or a top-up adds or removes money, the fief's highest value is scaled by the same factor as its value
    role: condition
    status: missing
    span:
      start: 0
      end: 145
    subjects:
      - fiefs.peak_scaled
logic_claims:
  - CLAIM-49201F9C0050AE4C
id: REQ-decision-d272-2-money-scales-the-highest-value
type: req
---
When gains are swept out, or a lease change or a top-up adds or removes money, the fief's highest value is scaled by the same factor as its value.

## Context

Reason not stated beyond the decision's own text.

## Source

> The fall of D-246 is measured per unit, as a fund's is, so that moving money doesn't change it: when gains are swept out, or a lease change or a top-up adds or removes money, the fief's highest value is scaled by the same factor as its value. A sweep is then not a fall, and a top-up is not a new high and can't lift a suspension. A fief whose value is zero takes no money, and a fief's whole value can't be taken out: closing is how it gives everything back.

docs/DESIGN.md, D-272.