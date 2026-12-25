---
title: The page of an order says whether its thesis changed since
status: open
firmness: exploratory
tags:
  - ui
  - approvals
  - thesis
semantic_text: The built-in UI must name, for an order that waits for the owner's approval, the version of the thesis it was written under, must say while the request is open whether the text has changed since or that this isn't known, and must offer the approval all the same.
rationale: A fief follows its thesis as it is now, and an order written before a change stays as it is. The owner decides on it and needs to know that it may rest on the earlier text.
origin:
  kind: agent
  ref: Coordinator session's brief on the thesis a fief follows, 2026-12-25
  recorded_at: '2026-12-25T16:09:38.991Z'
semantic_inventory:
  - claim_key: CLAIM-F2A1D2496E4BFDA8
    claim_text: The built-in UI must name, for an order that waits for the owner's approval, the version of the thesis it was written under, must say while the request is open whether the text has changed since or that this isn't known, and must offer the approval all the same
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 261
    subjects:
      - ui.order_thesis_since
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 86a6d93c13065521e699d44a2eb2186dd9f45966c8a96300e8d74e92aa6dfad9
logic_claims:
  - CLAIM-F2A1D2496E4BFDA8
id: REQ-ui-order-thesis-since
type: req
---
The built-in UI must name, for an order that waits for the owner's approval, the version of the thesis it was written under, must say while the request is open whether the text has changed since or that this isn't known, and must offer the approval all the same.

## Context

A fief follows its thesis as it is now, and an order written before a change stays as it is. The owner decides on it and needs to know that it may rest on the earlier text.

## Source

> An intent that waits when the thesis changes stays as it is, and the screen that approves it says which version it was written under and that the text has changed since.

Coordinator session's brief on the thesis a fief follows, 2026-12-25; D-301, docs/DESIGN.md at 9bcfdb17.