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
  - decision:D-294
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T14:45:19.429Z'
semantic_text: An order is not settled, by its caller or by the owner, while a kept fill whose report named its intent, or the order on its account or on none, is in no book, whichever fief it is kept under; a fief is neither approved again, handed over nor closed while any fill of its orders is kept and in no book; a kept fill is done once its execution ID is booked for its intent or to the broker's order it named, and one that named no account is done by its order only when a single account has an order of that ID; for a fief it is done too once the owner said that it isn't that fief's; a kept fill suspends, besides the fief of its intent, every active fief that has the order its report named and whose books lack it, also when the intent is unknown, with all of them locked in the order of their IDs.
rationale: 'Settled over a fill the books lack, a fief would be active with no usage though it holds the units, or hand over less than it holds: an unexplained difference suspends the fief until it is explained (D-247), or until the owner says that the fill isn''t the fief''s (D-294).'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 542fabe0498957937a28ac04952a724a11af28f40ed81881539cebf585f4c4a3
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
  - claim_key: CLAIM-B3AF65448A4066EC
    claim_text: for a fief it is done too once the owner said that it isn't that fief's
    role: descriptive
    status: missing
    span:
      start: 508
      end: 579
    subjects:
      - execution.kept_fill_hold
  - claim_key: CLAIM-56251B3FC844CC93
    claim_text: a kept fill suspends, besides the fief of its intent, every active fief that has the order its report named and whose books lack it, also when the intent is unknown, with all of them locked in the order of their IDs
    role: normative
    status: ontology_gap
    span:
      start: 581
      end: 796
    subjects:
      - execution.kept_fill_hold
logic_claims:
  - CLAIM-9FB6B914E8F73272
  - CLAIM-955B5BEE094DA69A
  - CLAIM-CC3C12A0E209A3DB
  - CLAIM-B3AF65448A4066EC
  - CLAIM-56251B3FC844CC93
id: REQ-execution-kept-fill-holds-back
type: req
---
An order is not settled, by its caller or by the owner, while a kept fill whose report named its intent, or the order on its account or on none, is in no book, whichever fief it is kept under; a fief is neither approved again, handed over nor closed while any fill of its orders is kept and in no book; a kept fill is done once its execution ID is booked for its intent or to the broker's order it named, and one that named no account is done by its order only when a single account has an order of that ID; for a fief it is done too once the owner said that it isn't that fief's; a kept fill suspends, besides the fief of its intent, every active fief that has the order its report named and whose books lack it, also when the intent is unknown, with all of them locked in the order of their IDs.

## Context

Settled over a fill the books lack, a fief would be active with no usage though it holds the units, or hand over less than it holds: an unexplained difference suspends the fief until it is explained (D-247), or until the owner says that the fill isn't the fief's (D-294).

## Source

> **[D-294]** "It isn't this fief's" ends the keeping: the fill stays as a record with the owner's answer. Where it can be booked as it stands, it is booked on the account it names, outside any fief, as D-247 does for a closed fief.

Author decisions D-279, D-280, D-292 and D-294, its first answer, in section 4 of docs/DESIGN.md, with the coordinator session's brief for accounts kept for agents, 2026-12-24.