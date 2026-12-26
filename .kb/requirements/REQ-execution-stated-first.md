---
title: What the list says is filled explains the units first
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-281
semantic_text: What the broker's list says is filled explains the account's units before any order that only may have traded, if the units fit it.
rationale: Otherwise an order that may have traded was taken to have cost what a certain one did, which hid missing cash, and only one of several fees was allowed for, which found a shortage where there was none.
origin:
  kind: agent
  ref: Coordinator session's brief with five follow-ups of the review of the order gateway's comparison with the broker (N1 to N5), under decisions D-247 and D-281, 2026-12-24
  recorded_at: '2026-12-24T21:37:13.126Z'
semantic_inventory:
  - claim_key: CLAIM-9C4C1DE75170B339
    claim_text: What the broker's list says is filled explains the account's units before any order that only may have traded, if the units fit it
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 130
    subjects:
      - execution.orders_stated_first
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 390e8fdd875477467d349b6d68bcdf9dbf17d7b06940e0c0e80caed96de74179
logic_claims:
  - CLAIM-9C4C1DE75170B339
id: REQ-execution-stated-first
type: req
---
What the broker's list says is filled explains the account's units before any order that only may have traded, if the units fit it.

## Context

Otherwise an order that may have traded was taken to have cost what a certain one did, which hid missing cash, and only one of several fees was allowed for, which found a shortage where there was none.

## Source



Decisions D-247 and D-281 in section 4 of docs/DESIGN.md, and Coordinator session's brief with five follow-ups of the review of the order gateway's comparison with the broker (N1 to N5), under decisions D-247 and D-281, 2026-12-24