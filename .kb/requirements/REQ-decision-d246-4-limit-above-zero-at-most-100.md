---
title: A fief's drawdown limit is above 0 and at most 100%.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-246#4
origin:
  kind: import
  ref: design-decisions:D-246#4
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: A fief's drawdown limit is above 0 and at most 100%.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8d318da771f8c7f17f96a3032f71e9dab47703d9bca1d4bd80bd803bd7f526fb
semantic_inventory:
  - claim_key: CLAIM-72D7213FBF04D933
    claim_text: A fief's drawdown limit is above 0 and at most 100%
    role: descriptive
    status: missing
    span:
      start: 0
      end: 51
    subjects:
      - fiefs.drawdown_range
logic_claims:
  - CLAIM-72D7213FBF04D933
id: REQ-decision-d246-4-limit-above-zero-at-most-100
type: req
---
A fief's drawdown limit is above 0 and at most 100%.

## Context

Reason not stated beyond the decision's own text.

## Source

> Each fief has a drawdown limit, a percentage the owner sets. When the fief's value falls that far below its highest value so far, the fief is suspended and an attention item (D-130) offers the same separately confirmed sale. Nothing sells by itself. The limit is above 0 and at most 100%, and the approval form suggests 20%. At 100% only a fief that has lost everything is suspended. The fall is measured per unit (D-272).

docs/DESIGN.md, D-246.