---
title: A connector may deliver a day's volume with its close, and none is never read as zero
status: open
firmness: exploratory
tags:
  - ingest
  - decision:D-273
origin:
  kind: agent
  ref: Author decisions D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24
  recorded_at: '2026-12-24T18:26:38.836Z'
semantic_text: A connector delivers how many units of an instrument were traded on a day with the day's close; a delivered price without a volume is taken with no volume; a volume of zero is kept as zero; a volume that is negative or no plain decimal refuses the delivery; the eodhd connector delivers no volume that its source adjusted for a later split.
rationale: An older connector has to keep working, and a volume that is guessed or in other units than the close would let an order through that the owner's minimum forbids.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 282eb012126ba8caf1b78320139c8df0dfe443dba925b696c8e27691b3d05b9d
semantic_inventory:
  - claim_key: CLAIM-25274FB93AFBC4A8
    claim_text: A connector delivers how many units of an instrument were traded on a day with the day's close
    role: descriptive
    status: missing
    span:
      start: 0
      end: 94
    subjects:
      - ingest.price_volume
  - claim_key: CLAIM-A6DBA5925DFA6DF7
    claim_text: a delivered price without a volume is taken with no volume
    role: descriptive
    status: missing
    span:
      start: 96
      end: 154
    subjects:
      - ingest.price_volume
  - claim_key: CLAIM-BB71C7F8AA085375
    claim_text: a volume of zero is kept as zero
    role: descriptive
    status: missing
    span:
      start: 156
      end: 188
    subjects:
      - ingest.price_volume
  - claim_key: CLAIM-3637013BFDBF19E5
    claim_text: a volume that is negative or no plain decimal refuses the delivery
    role: descriptive
    status: missing
    span:
      start: 190
      end: 256
    subjects:
      - ingest.price_volume
  - claim_key: CLAIM-ADFCAD1FB7FA9099
    claim_text: the eodhd connector delivers no volume that its source adjusted for a later split
    role: descriptive
    status: missing
    span:
      start: 258
      end: 339
    subjects:
      - ingest.price_volume
logic_claims:
  - CLAIM-25274FB93AFBC4A8
  - CLAIM-A6DBA5925DFA6DF7
  - CLAIM-BB71C7F8AA085375
  - CLAIM-3637013BFDBF19E5
  - CLAIM-ADFCAD1FB7FA9099
id: REQ-ingest-price-volume
type: req
---
A connector delivers how many units of an instrument were traded on a day with the day's close; a delivered price without a volume is taken with no volume; a volume of zero is kept as zero; a volume that is negative or no plain decimal refuses the delivery; the eodhd connector delivers no volume that its source adjusted for a later split.

## Context

An older connector has to keep working, and a volume that is guessed or in other units than the close would let an order through that the owner's minimum forbids. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24.