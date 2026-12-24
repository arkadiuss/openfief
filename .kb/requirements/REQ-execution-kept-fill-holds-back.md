---
title: An order is not settled, by its caller or by the owner, while a kept fill whose report named it or its intent is in no book
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-247
  - decision:D-249
  - decision:D-267
  - decision:D-279
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the second review of the budget ledger, 2026-12-24
  recorded_at: '2026-12-24T01:25:17.243Z'
semantic_text: An order is not settled, by its caller or by the owner, while a kept fill whose report named it or its intent is in no book; a fief is neither approved again nor handed over while any fill of its orders is kept and in no book; a kept fill is done once its execution ID is booked for its intent or to the broker's order it named.
rationale: 'Settled over a fill the books lack, a fief would be active with no usage though it holds the units, or hand over less than it holds: an unexplained difference suspends the fief until it is explained (D-247).'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 501a92bd182acd6b1d358e032757d4fe2331a9b0c70004680e09840104113ee1
semantic_inventory:
  - claim_key: CLAIM-F22FFD687497F8E9
    claim_text: An order is not settled, by its caller or by the owner, while a kept fill whose report named it or its intent is in no book
    role: descriptive
    status: missing
    span:
      start: 0
      end: 123
    subjects:
      - execution.kept_fill_hold
  - claim_key: CLAIM-3897D469E9CB15DF
    claim_text: a fief is neither approved again nor handed over while any fill of its orders is kept and in no book
    role: descriptive
    status: missing
    span:
      start: 125
      end: 225
    subjects:
      - execution.kept_fill_hold
  - claim_key: CLAIM-7FE1919D1E322982
    claim_text: a kept fill is done once its execution ID is booked for its intent or to the broker's order it named
    role: descriptive
    status: missing
    span:
      start: 227
      end: 327
    subjects:
      - execution.kept_fill_hold
logic_claims:
  - CLAIM-F22FFD687497F8E9
  - CLAIM-3897D469E9CB15DF
  - CLAIM-7FE1919D1E322982
id: REQ-execution-kept-fill-holds-back
type: req
---
An order is not settled, by its caller or by the owner, while a kept fill whose report named it or its intent is in no book; a fief is neither approved again nor handed over while any fill of its orders is kept and in no book; a kept fill is done once its execution ID is booked for its intent or to the broker's order it named.

## Context

Settled over a fill the books lack, a fief would be active with no usage though it holds the units, or hand over less than it holds: an unexplained difference suspends the fief until it is explained (D-247). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the second review of the budget ledger, 2026-12-24.