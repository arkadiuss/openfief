---
title: The minimum-liquidity rule is given the calendar's last 20 completed days, and a day without a volume is missing
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-242
  - decision:D-248
  - decision:D-273
origin:
  kind: agent
  ref: Author decisions D-242, D-248, D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24
  recorded_at: '2026-12-24T18:26:54.251Z'
semantic_text: The turnover's days are the last 20 trading days that the instrument's calendar completed before today; a day without a stored price or without a volume is left out; no earlier day takes the place of a day left out; a day on which nothing was traded counts; an instrument whose market has no calendar has no turnover.
rationale: Filling a gap with an older day would hide that the volume isn't known, and the owner's minimum has to deny then.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d82774cb5dc0f22f104d8290ef8604ca41234bdfe78ff1e60a58e4816345d505
semantic_inventory:
  - claim_key: CLAIM-A8A3CDE8D3C2F10C
    claim_text: The turnover's days are the last 20 trading days that the instrument's calendar completed before today
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 102
    subjects:
      - execution.stored_turnover
  - claim_key: CLAIM-81DC5DA20623D6E5
    claim_text: a day without a stored price or without a volume is left out
    role: descriptive
    status: missing
    span:
      start: 104
      end: 164
    subjects:
      - execution.stored_turnover
  - claim_key: CLAIM-A2F12DA2326602F8
    claim_text: no earlier day takes the place of a day left out
    role: descriptive
    status: missing
    span:
      start: 166
      end: 214
    subjects:
      - execution.stored_turnover
  - claim_key: CLAIM-604A77EAD24AE42B
    claim_text: a day on which nothing was traded counts
    role: descriptive
    status: missing
    span:
      start: 216
      end: 256
    subjects:
      - execution.stored_turnover
  - claim_key: CLAIM-2A0BFAD8A7DEC1B3
    claim_text: an instrument whose market has no calendar has no turnover
    role: descriptive
    status: missing
    span:
      start: 258
      end: 316
    subjects:
      - execution.stored_turnover
logic_claims:
  - CLAIM-A8A3CDE8D3C2F10C
  - CLAIM-81DC5DA20623D6E5
  - CLAIM-A2F12DA2326602F8
  - CLAIM-604A77EAD24AE42B
  - CLAIM-2A0BFAD8A7DEC1B3
id: REQ-execution-stored-turnover
type: req
---
The turnover's days are the last 20 trading days that the instrument's calendar completed before today; a day without a stored price or without a volume is left out; no earlier day takes the place of a day left out; a day on which nothing was traded counts; an instrument whose market has no calendar has no turnover.

## Context

Filling a gap with an older day would hide that the volume isn't known, and the owner's minimum has to deny then. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-242, D-248, D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24.