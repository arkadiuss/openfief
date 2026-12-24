---
title: An intent awaiting the owner is released when it is withdrawn by the agent, denied by the owner or by a rule, expired or killed.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-249#9
origin:
  kind: import
  ref: design-decisions:D-249#9
  approved_by: author, 2026-12-24
  recorded_at: '2026-12-24T11:11:34.000Z'
approved_by: author, 2026-12-24
semantic_text: An intent awaiting the owner is released when it is withdrawn by the agent, denied by the owner or by a rule, expired or killed.
semantic_inventory:
  - claim_key: CLAIM-908CBE05AE1B4082
    claim_text: An intent awaiting the owner is released when it is withdrawn by the agent, denied by the owner or by a rule, expired or killed
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 127
    subjects:
      - execution.awaiting_released
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: fb736fdd153f68f03de8bc3f0bdc163b9486f833a86653917eb682afac7e514c
logic_claims:
  - CLAIM-908CBE05AE1B4082
approval_ref: the author's answer in the session of 2026-12-24, agreeing to this reason word for word
id: REQ-decision-d249-9-awaiting-intent-released-or-withdrawn
type: req
---
An intent awaiting the owner is released when it is withdrawn by the agent, denied by the owner or by a rule, expired or killed.

## Context

Reason not stated beyond the decision's own text.

## Why this changed

The agent that sent an intent can now withdraw it at any point before it is filled (D-283), so a withdrawal is one more way in which an intent waiting for the owner is released.

## Source

> awaiting --> released: withdrawn by the agent, denied by the owner or by a rule, expired or killed

docs/DESIGN.md, D-249.