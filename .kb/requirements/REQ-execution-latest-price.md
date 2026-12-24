---
title: The price band's quote is the connector's latest price with its source, and is never guessed
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-243
  - decision:D-248
  - decision:D-273
  - decision:D-277
  - decision:D-278
origin:
  kind: agent
  ref: Author decisions D-243, D-248, D-273, D-277, D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24
  recorded_at: '2026-12-24T19:49:06.474Z'
semantic_text: A quote is the latest price the owner's connector has of the instrument, with its currency, its source and its age in trading sessions; a price of the session now open is that session's, and any other is a last close; a price without a source, or of a session the calendar doesn't know as opened, makes no quote; no price makes a quote once the calendar has ended; an instrument the connector has no price of has no quote, so its intent is denied and its approval isn't taken; a price or a calendar that can't be asked for makes the check fail; a listing with another ISIN or another symbol is no price of the instrument.
rationale: An order can't be checked against a price nobody has, and one taken for fresher than it is would widen the band unseen.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 27d0f1c42a5495dc270c73cc77c32baf28d1ecda4bd27966122a1b1f9ebcb4b2
semantic_inventory:
  - claim_key: CLAIM-5380AE2722FD7F05
    claim_text: A quote is the latest price the owner's connector has of the instrument, with its currency, its source and its age in trading sessions
    role: descriptive
    status: missing
    span:
      start: 0
      end: 134
    subjects:
      - execution.latest_price
  - claim_key: CLAIM-DC085BC43B813691
    claim_text: a price of the session now open is that session's, and any other is a last close
    role: descriptive
    status: missing
    span:
      start: 136
      end: 216
    subjects:
      - execution.latest_price
  - claim_key: CLAIM-B989FB50FB631C1C
    claim_text: a price without a source, or of a session the calendar doesn't know as opened, makes no quote
    role: descriptive
    status: missing
    span:
      start: 218
      end: 311
    subjects:
      - execution.latest_price
  - claim_key: CLAIM-36A1401D12943C3F
    claim_text: no price makes a quote once the calendar has ended
    role: descriptive
    status: missing
    span:
      start: 313
      end: 363
    subjects:
      - execution.latest_price
  - claim_key: CLAIM-3303439484385ED2
    claim_text: an instrument the connector has no price of has no quote, so its intent is denied and its approval isn't taken
    role: normative
    status: ontology_gap
    span:
      start: 365
      end: 475
    subjects:
      - execution.latest_price
  - claim_key: CLAIM-06179F0D01F627E9
    claim_text: a price or a calendar that can't be asked for makes the check fail
    role: normative
    status: missing
    span:
      start: 477
      end: 543
    subjects:
      - execution.latest_price
  - claim_key: CLAIM-3F8F29555635AF13
    claim_text: a listing with another ISIN or another symbol is no price of the instrument
    role: descriptive
    status: missing
    span:
      start: 545
      end: 620
    subjects:
      - execution.latest_price
logic_claims:
  - CLAIM-5380AE2722FD7F05
  - CLAIM-DC085BC43B813691
  - CLAIM-B989FB50FB631C1C
  - CLAIM-36A1401D12943C3F
  - CLAIM-3303439484385ED2
  - CLAIM-06179F0D01F627E9
  - CLAIM-3F8F29555635AF13
id: REQ-execution-latest-price
type: req
---
A quote is the latest price the owner's connector has of the instrument, with its currency, its source and its age in trading sessions; a price of the session now open is that session's, and any other is a last close; a price without a source, or of a session the calendar doesn't know as opened, makes no quote; no price makes a quote once the calendar has ended; an instrument the connector has no price of has no quote, so its intent is denied and its approval isn't taken; a price or a calendar that can't be asked for makes the check fail; a listing with another ISIN or another symbol is no price of the instrument.

## Context

An order can't be checked against a price nobody has, and one taken for fresher than it is would widen the band unseen. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-243, D-248, D-273, D-277, D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the fiefs' rule parameters, 2026-12-24.