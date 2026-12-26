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
  recorded_at: '2026-12-25T02:20:02.684Z'
semantic_text: A connector delivers how many units of an instrument were traded on a day with the day's close; a delivered price without a volume is taken with no volume; a volume of zero is kept as zero; a volume that is negative or no plain decimal refuses the delivery; the eodhd connector delivers no volume that its source adjusted for a later split; the eodhd connector delivers a volume only under the symbol of the listing it was read from; the eodhd connector delivers a close without a volume when the source's volume or adjusted close is no number; the eodhd connector reads the last day it delivered again with the next sync.
rationale: An older connector has to keep working, and a volume that is guessed or in other units than the close would let an order through that the owner's minimum forbids.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: cd9e271ef376c98a5d62af2ad2fed699429d6d257924499f82d093e06375c00c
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
  - claim_key: CLAIM-EF7E6DE684548BE4
    claim_text: the eodhd connector delivers a volume only under the symbol of the listing it was read from
    role: descriptive
    status: missing
    span:
      start: 341
      end: 432
    subjects:
      - ingest.price_volume
  - claim_key: CLAIM-EC4816E35A297BDB
    claim_text: the eodhd connector delivers a close without a volume when the source's volume or adjusted close is no number
    role: normative
    status: ontology_gap
    span:
      start: 434
      end: 543
    subjects:
      - ingest.price_volume
  - claim_key: CLAIM-120CDFECF7DF947F
    claim_text: the eodhd connector reads the last day it delivered again with the next sync
    role: descriptive
    status: missing
    span:
      start: 545
      end: 621
    subjects:
      - ingest.price_volume
logic_claims:
  - CLAIM-25274FB93AFBC4A8
  - CLAIM-A6DBA5925DFA6DF7
  - CLAIM-BB71C7F8AA085375
  - CLAIM-3637013BFDBF19E5
  - CLAIM-ADFCAD1FB7FA9099
  - CLAIM-EF7E6DE684548BE4
  - CLAIM-EC4816E35A297BDB
  - CLAIM-120CDFECF7DF947F
id: REQ-ingest-price-volume
type: req
---
A connector delivers how many units of an instrument were traded on a day with the day's close; a delivered price without a volume is taken with no volume; a volume of zero is kept as zero; a volume that is negative or no plain decimal refuses the delivery; the eodhd connector delivers no volume that its source adjusted for a later split; the eodhd connector delivers a volume only under the symbol of the listing it was read from; the eodhd connector delivers a close without a volume when the source's volume or adjusted close is no number; the eodhd connector reads the last day it delivered again with the next sync.

## Context

An older connector has to keep working, and a volume that is guessed or in other units than the close would let an order through that the owner's minimum forbids. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24.