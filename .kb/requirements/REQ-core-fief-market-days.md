---
title: A fief's market days are the simulated venue's, and none are told for an instrument from elsewhere
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-260
semantic_text: The core tells a fief's trading sessions only when the simulated venue trades every instrument the fief holds or may trade, and fails otherwise; a day's prices have arrived when a close of that day is stored of each of these instruments.
rationale: A schedule on a calendar that isn't the market's would wake the agent on the wrong days, and one that wakes before a price is stored would have it decide on yesterday's.
origin:
  kind: agent
  ref: Author decision D-260 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-25
  recorded_at: '2026-12-25T10:55:50.000Z'
semantic_inventory:
  - claim_key: CLAIM-772788082655FD6E
    claim_text: The core tells a fief's trading sessions only when the simulated venue trades every instrument the fief holds or may trade, and fails otherwise
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 143
    subjects:
      - core.fief_market_days
  - claim_key: CLAIM-A0D84BE00115FB66
    claim_text: a day's prices have arrived when a close of that day is stored of each of these instruments
    role: normative
    status: ontology_gap
    span:
      start: 145
      end: 236
    subjects:
      - core.fief_market_days
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a2d6b24297a0661d0f7ea34a0a9b58c11169b2679bb09ac9ca0f0ce8df630908
logic_claims:
  - CLAIM-772788082655FD6E
  - CLAIM-A0D84BE00115FB66
id: REQ-core-fief-market-days
type: req
---
The core tells a fief's trading sessions only when the simulated venue trades every instrument the fief holds or may trade, and fails otherwise; a day's prices have arrived when a close of that day is stored of each of these instruments.

## Context

A schedule on a calendar that isn't the market's would wake the agent on the wrong days, and one that wakes before a price is stored would have it decide on yesterday's.

## Source

Author decision D-260 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-25.