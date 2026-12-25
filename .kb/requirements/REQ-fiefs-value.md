---
title: A fief's value is its cash and its units at their closes, known as a whole or not at all
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-21
  - decision:D-236
  - decision:D-272
  - decision:D-278
semantic_text: A fief's cash is its lease less the cost of its holdings and less its shortfall; a fief's value is its cash and its units at their latest closes in the lease's currency; a holding whose close is missing, too old, disputed, in another currency or of a market without a calendar leaves the whole value unknown for that reason; nothing stands in for a close; a value below zero is zero.
rationale: A value made up in part would move the drawdown limit's peak or suspend a fief on a guess.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: fcf16043c73a145c0ff327e751bd2f3c7dd489f9b03b29b87e2c422f8cb8ddbc
semantic_inventory:
  - claim_key: CLAIM-3A7BE582CBFFC1DF
    claim_text: A fief's cash is its lease less the cost of its holdings and less its shortfall
    role: descriptive
    status: missing
    span:
      start: 0
      end: 79
    subjects:
      - fiefs.value
  - claim_key: CLAIM-58929B8BB734C13C
    claim_text: a fief's value is its cash and its units at their latest closes in the lease's currency
    role: descriptive
    status: missing
    span:
      start: 81
      end: 168
    subjects:
      - fiefs.value
  - claim_key: CLAIM-0371517305BDBF73
    claim_text: a holding whose close is missing, too old, disputed, in another currency or of a market without a calendar leaves the whole value unknown for that reason
    role: descriptive
    status: missing
    span:
      start: 170
      end: 323
    subjects:
      - fiefs.value
  - claim_key: CLAIM-A704EB47AA320426
    claim_text: nothing stands in for a close
    role: descriptive
    status: missing
    span:
      start: 325
      end: 354
    subjects:
      - fiefs.value
  - claim_key: CLAIM-467EF9E0A3A4EA11
    claim_text: a value below zero is zero
    role: descriptive
    status: missing
    span:
      start: 356
      end: 382
    subjects:
      - fiefs.value
logic_claims:
  - CLAIM-3A7BE582CBFFC1DF
  - CLAIM-58929B8BB734C13C
  - CLAIM-0371517305BDBF73
  - CLAIM-A704EB47AA320426
  - CLAIM-467EF9E0A3A4EA11
origin:
  kind: agent
  ref: Author decisions D-21, D-94, D-110, D-112, D-246, D-267, D-272 and D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's value, 2026-12-25
  recorded_at: '2026-12-25T01:45:43.994Z'
id: REQ-fiefs-value
type: req
---
A fief's cash is its lease less the cost of its holdings and less its shortfall; a fief's value is its cash and its units at their latest closes in the lease's currency; a holding whose close is missing, too old, disputed, in another currency or of a market without a calendar leaves the whole value unknown for that reason; nothing stands in for a close; a value below zero is zero.

## Context

A value made up in part would move the drawdown limit's peak or suspend a fief on a guess. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-21, D-94, D-110, D-112, D-246, D-267, D-272 and D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's value, 2026-12-25.