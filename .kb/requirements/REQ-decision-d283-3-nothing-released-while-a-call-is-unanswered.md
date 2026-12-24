---
title: Where the agent withdraws while a call to the broker is still unanswered, nothing is released until the lookup shows the broker never took the order.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-283#3
origin:
  kind: import
  ref: design-decisions:D-283#3
  approved_by: author, 2026-12-24
  recorded_at: '2026-12-24T10:29:56.000Z'
approved_by: author, 2026-12-24
semantic_text: Where the agent withdraws while a call to the broker is still unanswered, nothing is released until the lookup shows the broker never took the order.
semantic_inventory:
  - claim_key: CLAIM-529A1DC482B1FEBF
    claim_text: Where the agent withdraws while a call to the broker is still unanswered, nothing is released until the lookup shows the broker never took the order
    role: descriptive
    status: missing
    span:
      start: 0
      end: 148
    subjects:
      - execution.withdrawal_unanswered
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e26f33b6cc878855631bbdb1a5de66403a9eab5db55a40f5cf10b70fa36f46db
logic_claims:
  - CLAIM-529A1DC482B1FEBF
id: REQ-decision-d283-3-nothing-released-while-a-call-is-unanswered
type: req
---
Where the agent withdraws while a call to the broker is still unanswered, nothing is released until the lookup shows the broker never took the order.

## Context

Reason not stated beyond the decision's own text.

## Source

> Where the agent withdraws while a call to the broker is still unanswered, nothing is released until the lookup shows the broker never took the order, and the reservation stays held until then.

docs/DESIGN.md, D-283.