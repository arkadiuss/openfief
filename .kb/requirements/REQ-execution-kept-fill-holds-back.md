---
title: An order is not settled, by its caller or by the owner, while a kept fill whose report named its intent, or the order on its account or on none, is in no book, whichever fief it is kept under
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
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the third review of the budget ledger, 2026-12-24
  recorded_at: '2026-12-24T02:54:19.671Z'
semantic_text: An order is not settled, by its caller or by the owner, while a kept fill whose report named its intent, or the order on its account or on none, is in no book, whichever fief it is kept under; a fief is neither approved again, handed over nor closed while any fill of its orders is kept and in no book; a kept fill is done once its execution ID is booked for its intent or to the broker's order it named.
rationale: 'Settled over a fill the books lack, a fief would be active with no usage though it holds the units, or hand over less than it holds: an unexplained difference suspends the fief until it is explained (D-247).'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c46788a2eb7a20974375c5c7337e4844dbeed3aec9e27e3062e8a3df10203f34
semantic_inventory:
  - claim_key: CLAIM-9FB6B914E8F73272
    claim_text: An order is not settled, by its caller or by the owner, while a kept fill whose report named its intent, or the order on its account or on none, is in no book, whichever fief it is kept under
    role: descriptive
    status: missing
    span:
      start: 0
      end: 191
    subjects:
      - execution.kept_fill_hold
  - claim_key: CLAIM-955B5BEE094DA69A
    claim_text: a fief is neither approved again, handed over nor closed while any fill of its orders is kept and in no book
    role: descriptive
    status: missing
    span:
      start: 193
      end: 301
    subjects:
      - execution.kept_fill_hold
  - claim_key: CLAIM-7FE1919D1E322982
    claim_text: a kept fill is done once its execution ID is booked for its intent or to the broker's order it named
    role: descriptive
    status: missing
    span:
      start: 303
      end: 403
    subjects:
      - execution.kept_fill_hold
logic_claims:
  - CLAIM-9FB6B914E8F73272
  - CLAIM-955B5BEE094DA69A
  - CLAIM-7FE1919D1E322982
id: REQ-execution-kept-fill-holds-back
type: req
---
An order is not settled, by its caller or by the owner, while a kept fill whose report named its intent, or the order on its account or on none, is in no book, whichever fief it is kept under; a fief is neither approved again, handed over nor closed while any fill of its orders is kept and in no book; a kept fill is done once its execution ID is booked for its intent or to the broker's order it named.

## Context

Settled over a fill the books lack, a fief would be active with no usage though it holds the units, or hand over less than it holds: an unexplained difference suspends the fief until it is explained (D-247). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the third review of the budget ledger, 2026-12-24.