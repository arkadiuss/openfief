---
title: If a rule denies at the moment of approval, the intent's reservation is released.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-277#2
origin:
  kind: import
  ref: design-decisions:D-277#2
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: If a rule denies at the moment of approval, the intent's reservation is released.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d8c50ab98844a2a2d849c22286a3cbcb791381b2b81ae957586cb4cdd276e511
semantic_inventory:
  - claim_key: CLAIM-D597B2EE847A76BD
    claim_text: If a rule denies at the moment of approval, the intent's reservation is released
    role: condition
    status: missing
    span:
      start: 0
      end: 80
    subjects:
      - execution.denied_at_approval
logic_claims:
  - CLAIM-D597B2EE847A76BD
id: REQ-decision-d277-2-denied-at-approval-releases
type: req
---
If a rule denies at the moment of approval, the intent's reservation is released.

## Context

Reason not stated beyond the decision's own text.

## Source

> An intent that waited for the owner is checked against the pre-trade rules again at the moment of approval. If a rule now denies, its reservation is released and the agent and the owner are told which rule. If a rule can't be checked then, because its data is missing, the approval isn't taken: the request keeps waiting and the owner approves again later. Routing follows an approval at once, and before the session opens the order rests at the broker. The rate limit is judged when an intent is sent and not again.

docs/DESIGN.md, D-277.