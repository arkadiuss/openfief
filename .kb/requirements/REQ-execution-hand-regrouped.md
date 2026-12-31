---
title: No unit of an order is booked twice when an import regroups it
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-291
origin:
  kind: agent
  ref: D-291 and D-305 of docs/DESIGN.md, with the coordinator session's brief of 2026-12-30 on imports that regroup an order's lost parts
  recorded_at: '2026-12-30T17:16:30.471Z'
rationale: A bank may bring an order's units back in parts that mix lost and new ones. A true yes to such a one as another part of the order booked the lost units a second time.
semantic_text: While units of a booked part are missing from the import, each transaction that may have some of them is asked about as the lost part, by itself or with more of the order, and never as another part; what is missing is what the lost fills had, less what the import has under other names, but for what those brought besides; a no to being the lost part is about the fills lost by then, and the same transaction is asked about again once the import loses another; a yes to a transaction whose further units have a cost or a fee that can't be told is refused with what the owner can do, and books and keeps nothing.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 9eaae508b4d3c484f37427c1d37197fe14abb281e638dd524245db6fddd12b36
semantic_inventory:
  - claim_key: CLAIM-226CD31EE38471D7
    claim_text: While units of a booked part are missing from the import, each transaction that may have some of them is asked about as the lost part, by itself or with more of the order, and never as another part
    role: descriptive
    status: missing
    span:
      start: 0
      end: 197
    subjects:
      - execution.hand_regrouped
  - claim_key: CLAIM-CA0B31ABCF997971
    claim_text: what is missing is what the lost fills had, less what the import has under other names, but for what those brought besides
    role: descriptive
    status: missing
    span:
      start: 199
      end: 321
    subjects:
      - execution.hand_regrouped
  - claim_key: CLAIM-4E8A1C29A6B9C4C1
    claim_text: a no to being the lost part is about the fills lost by then, and the same transaction is asked about again once the import loses another
    role: descriptive
    status: missing
    span:
      start: 323
      end: 459
    subjects:
      - execution.hand_regrouped
  - claim_key: CLAIM-B680C0093635A811
    claim_text: a yes to a transaction whose further units have a cost or a fee that can't be told is refused with what the owner can do, and books and keeps nothing
    role: normative
    status: missing
    span:
      start: 461
      end: 610
    subjects:
      - execution.hand_regrouped
logic_claims:
  - CLAIM-226CD31EE38471D7
  - CLAIM-CA0B31ABCF997971
  - CLAIM-4E8A1C29A6B9C4C1
  - CLAIM-B680C0093635A811
id: REQ-execution-hand-regrouped
type: req
---
While units of a booked part are missing from the import, each transaction that may have some of them is asked about as the lost part, by itself or with more of the order, and never as another part; what is missing is what the lost fills had, less what the import has under other names, but for what those brought besides; a no to being the lost part is about the fills lost by then, and the same transaction is asked about again once the import loses another; a yes to a transaction whose further units have a cost or a fee that can't be told is refused with what the owner can do, and books and keeps nothing.

## Context

This requirement is exploratory: D-291 doesn't say what happens when an import loses a fill.

## Source

D-291 and D-305 of docs/DESIGN.md, with the coordinator session's brief of 2026-12-30 on imports that regroup an order's lost parts.