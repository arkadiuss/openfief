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
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the check of the budget ledger's follow-ups, 2026-12-24
  recorded_at: '2026-12-24T03:50:06.630Z'
semantic_text: An order is not settled, by its caller or by the owner, while a kept fill whose report named its intent, or the order on its account or on none, is in no book, whichever fief it is kept under; a fief is neither approved again, handed over nor closed while any fill of its orders is kept and in no book; a kept fill is done once its execution ID is booked for its intent or to the broker's order it named, and one that named no account is done by its order only when a single account has an order of that ID; a kept fill suspends, besides the fief of its intent, every active fief that has the order its report named and whose books lack it, also when the intent is unknown, with all of them locked in the order of their IDs.
rationale: 'Settled over a fill the books lack, a fief would be active with no usage though it holds the units, or hand over less than it holds: an unexplained difference suspends the fief until it is explained (D-247).'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b06b91297b189b9722eee8e35d69465e2ae57c8412ffb5bbf9702fb592885ee4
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
  - claim_key: CLAIM-CC3C12A0E209A3DB
    claim_text: a kept fill is done once its execution ID is booked for its intent or to the broker's order it named, and one that named no account is done by its order only when a single account has an order of that ID
    role: normative
    status: ontology_gap
    span:
      start: 303
      end: 506
    subjects:
      - execution.kept_fill_hold
  - claim_key: CLAIM-56251B3FC844CC93
    claim_text: a kept fill suspends, besides the fief of its intent, every active fief that has the order its report named and whose books lack it, also when the intent is unknown, with all of them locked in the order of their IDs
    role: normative
    status: ontology_gap
    span:
      start: 508
      end: 723
    subjects:
      - execution.kept_fill_hold
logic_claims:
  - CLAIM-9FB6B914E8F73272
  - CLAIM-955B5BEE094DA69A
  - CLAIM-CC3C12A0E209A3DB
  - CLAIM-56251B3FC844CC93
id: REQ-execution-kept-fill-holds-back
type: req
---
An order is not settled, by its caller or by the owner, while a kept fill whose report named its intent, or the order on its account or on none, is in no book, whichever fief it is kept under; a fief is neither approved again, handed over nor closed while any fill of its orders is kept and in no book; a kept fill is done once its execution ID is booked for its intent or to the broker's order it named, and one that named no account is done by its order only when a single account has an order of that ID; a kept fill suspends, besides the fief of its intent, every active fief that has the order its report named and whose books lack it, also when the intent is unknown, with all of them locked in the order of their IDs.

## Context

Settled over a fill the books lack, a fief would be active with no usage though it holds the units, or hand over less than it holds: an unexplained difference suspends the fief until it is explained (D-247). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the check of the budget ledger's follow-ups, 2026-12-24.