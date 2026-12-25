---
title: A holding is valued by the latest stored close of a session that had closed, under exactly its ISIN and symbol
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-94
  - decision:D-110
  - decision:D-112
  - decision:D-278
semantic_text: The close of an instrument at a moment is the latest stored one of a session that had closed by then, from the instrument's own source; a close that another source's price is flagged against is disputed until the owner acknowledges the check; a session whose close isn't stored is awaited until a later session's close is; a close is provisional until a later one is stored; the newest close is overdue once more than five sessions opened after its own; the closes are read on the connection of the transaction that asks.
rationale: A close taken before its session's own is in would hide that session's price for good.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 85d2146654a8dcb93ee3766472ba198671116a1895a895fc41412fbd9618311a
semantic_inventory:
  - claim_key: CLAIM-2C74279148A623E2
    claim_text: The close of an instrument at a moment is the latest stored one of a session that had closed by then, from the instrument's own source
    role: descriptive
    status: missing
    span:
      start: 0
      end: 134
    subjects:
      - execution.stored_closes
  - claim_key: CLAIM-419F61FFF34283D4
    claim_text: a close that another source's price is flagged against is disputed until the owner acknowledges the check
    role: descriptive
    status: missing
    span:
      start: 136
      end: 241
    subjects:
      - execution.stored_closes
  - claim_key: CLAIM-52EA365DF5205DF1
    claim_text: a session whose close isn't stored is awaited until a later session's close is
    role: descriptive
    status: missing
    span:
      start: 243
      end: 321
    subjects:
      - execution.stored_closes
  - claim_key: CLAIM-0082AA9B5EC80FA4
    claim_text: a close is provisional until a later one is stored
    role: descriptive
    status: missing
    span:
      start: 323
      end: 373
    subjects:
      - execution.stored_closes
  - claim_key: CLAIM-3DD874A5D08BF4D5
    claim_text: the newest close is overdue once more than five sessions opened after its own
    role: descriptive
    status: ambiguous
    span:
      start: 375
      end: 452
    subjects:
      - execution.stored_closes
  - claim_key: CLAIM-48600EDCBAF207DB
    claim_text: the closes are read on the connection of the transaction that asks
    role: descriptive
    status: missing
    span:
      start: 454
      end: 520
    subjects:
      - execution.stored_closes
logic_claims:
  - CLAIM-2C74279148A623E2
  - CLAIM-419F61FFF34283D4
  - CLAIM-52EA365DF5205DF1
  - CLAIM-0082AA9B5EC80FA4
  - CLAIM-3DD874A5D08BF4D5
  - CLAIM-48600EDCBAF207DB
origin:
  kind: agent
  ref: Author decisions D-21, D-94, D-110, D-112, D-246, D-267, D-272 and D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's value, 2026-12-25
  recorded_at: '2026-12-25T15:20:33.645Z'
id: REQ-execution-stored-closes
type: req
---
The close of an instrument at a moment is the latest stored one of a session that had closed by then, from the instrument's own source; a close that another source's price is flagged against is disputed until the owner acknowledges the check; a session whose close isn't stored is awaited until a later session's close is; a close is provisional until a later one is stored; the newest close is overdue once more than five sessions opened after its own; the closes are read on the connection of the transaction that asks.

## Context

A close taken before its session's own is in would hide that session's price for good. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-21, D-94, D-110, D-112, D-246, D-267, D-272 and D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's value, 2026-12-25.