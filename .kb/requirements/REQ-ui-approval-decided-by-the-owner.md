---
title: Only the owner's own act decides a request
status: open
firmness: exploratory
tags:
  - ui
  - approvals
  - decision:D-244
semantic_text: The built-in UI must decide on an approval request only by an act of the owner's on its page, and must decide nothing when a link to it is opened.
rationale: 'D-244: a notification carries only a link, never an approve action. Viewers and demo sessions get neither the pages nor the actions, and a request from another site is refused.'
origin:
  kind: agent
  ref: Coordinator session's brief for the approvals page, 2026-12-24
  recorded_at: '2026-12-24T11:50:38.652Z'
semantic_inventory:
  - claim_key: CLAIM-189023739EAF1E0C
    claim_text: The built-in UI must decide on an approval request only by an act of the owner's on its page, and must decide nothing when a link to it is opened
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 145
    subjects:
      - ui.decision_taker
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 78732b599f4c20c6600259d1f8f768bd149e6a232beaaa8bb60adcdf83c36541
logic_claims:
  - CLAIM-189023739EAF1E0C
id: REQ-ui-approval-decided-by-the-owner
type: req
---
The built-in UI must decide on an approval request only by an act of the owner's on its page, and must decide nothing when a link to it is opened.

## Context

D-244: a notification carries only a link, never an approve action. Viewers and demo sessions get neither the pages nor the actions, and a request from another site is refused.

## Source

> Notifications link there and never approve (D-244).

Coordinator session's brief for the approvals page, 2026-12-24.