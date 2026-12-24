---
title: An intent that waited for the owner is checked against the pre-trade rules again at the moment of approval.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-277#1
origin:
  kind: import
  ref: design-decisions:D-277#1
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: An intent that waited for the owner is checked against the pre-trade rules again at the moment of approval.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6c9c979628890a392c47ae30cbbfd6b446fb0cdc8322a5c5a635aff33fedafa8
semantic_inventory:
  - claim_key: CLAIM-C06368986F35065B
    claim_text: An intent that waited for the owner is checked against the pre-trade rules again at the moment of approval
    role: descriptive
    status: missing
    span:
      start: 0
      end: 106
    subjects:
      - execution.checked_again
logic_claims:
  - CLAIM-C06368986F35065B
id: REQ-decision-d277-1-rules-checked-again-at-approval
type: req
---
An intent that waited for the owner is checked against the pre-trade rules again at the moment of approval.

## Context

Reason not stated beyond the decision's own text.

## Source

> An intent that waited for the owner is checked against the pre-trade rules again at the moment of approval. If a rule now denies, its reservation is released and the agent and the owner are told which rule. If a rule can't be checked then, because its data is missing, the approval isn't taken: the request keeps waiting and the owner approves again later. Routing follows an approval at once, and before the session opens the order rests at the broker. The rate limit is judged when an intent is sent and not again.

docs/DESIGN.md, D-277.