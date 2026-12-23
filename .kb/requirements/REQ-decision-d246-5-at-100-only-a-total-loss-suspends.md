---
title: At a drawdown limit of 100% only a fief that has lost everything is suspended.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-246#5
origin:
  kind: import
  ref: design-decisions:D-246#5
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: At a drawdown limit of 100% only a fief that has lost everything is suspended.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b0e758401a365f4e38aa19aec26b7ca564104e707f80c233d8cec5839def4022
semantic_inventory:
  - claim_key: CLAIM-EE887FA41D689FF8
    claim_text: At a drawdown limit of 100% only a fief that has lost everything is suspended
    role: descriptive
    status: missing
    span:
      start: 0
      end: 77
    subjects:
      - fiefs.drawdown_total_loss
logic_claims:
  - CLAIM-EE887FA41D689FF8
id: REQ-decision-d246-5-at-100-only-a-total-loss-suspends
type: req
---
At a drawdown limit of 100% only a fief that has lost everything is suspended.

## Context

Reason not stated beyond the decision's own text.

## Source

> Each fief has a drawdown limit, a percentage the owner sets. When the fief's value falls that far below its highest value so far, the fief is suspended and an attention item (D-130) offers the same separately confirmed sale. Nothing sells by itself. The limit is above 0 and at most 100%, and the approval form suggests 20%. At 100% only a fief that has lost everything is suspended. The fall is measured per unit (D-272).

docs/DESIGN.md, D-246.