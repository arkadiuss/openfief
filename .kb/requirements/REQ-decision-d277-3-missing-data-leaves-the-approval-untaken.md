---
title: 'If a rule can''t be checked at the moment of approval, because its data is missing, the approval isn''t taken: the request keeps waiting and the owner approves again later.'
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-277#3
origin:
  kind: import
  ref: design-decisions:D-277#3
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: 'If a rule can''t be checked at the moment of approval, because its data is missing, the approval isn''t taken: the request keeps waiting and the owner approves again later.'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5c45d95fa676922d3798cae8ac651c9cfa208e259bcca28581ce54a62cdfd8cb
semantic_inventory:
  - claim_key: CLAIM-094D067F4268E9DD
    claim_text: 'If a rule can''t be checked at the moment of approval, because its data is missing, the approval isn''t taken: the request keeps waiting and the owner approves again later'
    role: condition
    status: missing
    span:
      start: 0
      end: 169
    subjects:
      - execution.approval_missing_data
logic_claims:
  - CLAIM-094D067F4268E9DD
id: REQ-decision-d277-3-missing-data-leaves-the-approval-untaken
type: req
---
If a rule can't be checked at the moment of approval, because its data is missing, the approval isn't taken: the request keeps waiting and the owner approves again later.

## Context

Reason not stated beyond the decision's own text.

## Source

> An intent that waited for the owner is checked against the pre-trade rules again at the moment of approval. If a rule now denies, its reservation is released and the agent and the owner are told which rule. If a rule can't be checked then, because its data is missing, the approval isn't taken: the request keeps waiting and the owner approves again later. Routing follows an approval at once, and before the session opens the order rests at the broker. The rate limit is judged when an intent is sent and not again.

docs/DESIGN.md, D-277.