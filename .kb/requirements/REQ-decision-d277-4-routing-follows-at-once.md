---
title: Routing follows an approval at once.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-277#4
origin:
  kind: import
  ref: design-decisions:D-277#4
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: Routing follows an approval at once.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 1cef75dd5952a2da69854d8353a3c2f53068fc00e028ae57af9ff484a229a808
semantic_inventory:
  - claim_key: CLAIM-A71936DAEC0C3AD5
    claim_text: Routing follows an approval at once
    role: descriptive
    status: missing
    span:
      start: 0
      end: 35
    subjects:
      - execution.routing_after_approval
logic_claims:
  - CLAIM-A71936DAEC0C3AD5
id: REQ-decision-d277-4-routing-follows-at-once
type: req
---
Routing follows an approval at once.

## Context

Reason not stated beyond the decision's own text.

## Source

> An intent that waited for the owner is checked against the pre-trade rules again at the moment of approval. If a rule now denies, its reservation is released and the agent and the owner are told which rule. If a rule can't be checked then, because its data is missing, the approval isn't taken: the request keeps waiting and the owner approves again later. Routing follows an approval at once, and before the session opens the order rests at the broker. The rate limit is judged when an intent is sent and not again.

docs/DESIGN.md, D-277.