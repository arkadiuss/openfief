---
title: The core checks every open fief against its drawdown limit each minute while trading is on
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-246
  - decision:D-272
semantic_text: While trading is on the core checks every active and suspended fief against its drawdown limit each minute, which gives the cash that left a fief its value too; a fief that can't be checked keeps no other from being checked.
rationale: 'A minute''s round follows a fill, a close and an acknowledged price without being told of any. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-246, D-267 and D-272 in section 4 of docs/DESIGN.md, with the coordinator session's brief on checking the drawdown limit, 2026-12-26
  recorded_at: '2026-12-26T03:12:42.000Z'
semantic_inventory:
  - claim_key: CLAIM-D5EE2725E1939F9B
    claim_text: While trading is on the core checks every active and suspended fief against its drawdown limit each minute, which gives the cash that left a fief its value too
    role: descriptive
    status: missing
    span:
      start: 0
      end: 159
    subjects:
      - core.limits_watched
  - claim_key: CLAIM-C3F514F2CC67FC09
    claim_text: a fief that can't be checked keeps no other from being checked
    role: normative
    status: missing
    span:
      start: 161
      end: 223
    subjects:
      - core.limits_watched
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 9c8c44fdd2533d5b81a4f17686c64b77dea2966f749a8edfdc64f85c0394ac12
logic_claims:
  - CLAIM-D5EE2725E1939F9B
  - CLAIM-C3F514F2CC67FC09
id: REQ-core-limits-watched
type: req
---
While trading is on the core checks every active and suspended fief against its drawdown limit each minute, which gives the cash that left a fief its value too; a fief that can't be checked keeps no other from being checked.

## Context

A minute's round follows a fill, a close and an acknowledged price without being told of any. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-246, D-267 and D-272 in section 4 of docs/DESIGN.md, with the coordinator session's brief on checking the drawdown limit, 2026-12-26.