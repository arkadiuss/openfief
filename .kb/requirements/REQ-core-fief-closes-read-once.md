---
title: Fiefs that hold the same instrument share one read of its closes
status: open
firmness: exploratory
tags:
  - fiefs
  - valuation
  - decision:D-94
  - decision:D-112
  - decision:D-246
rationale: Every fief's value used to compare the whole price history of every instrument that has a second source, so a list of twenty fiefs took seconds and each round of the watch as much.
origin:
  kind: agent
  ref: Coordinator session's message with a review of the fief's page, whose third point measured the time to list fiefs, under author decisions D-94, D-112 and D-246 in section 4 of docs/DESIGN.md, 2026-12-26
  recorded_at: '2026-12-26T06:51:36.334Z'
semantic_text: The core must read the closes of an instrument and their price checks once for a list of fiefs and once for a round of the drawdown watch, only for instruments the fiefs held, and must keep none of them for the next.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 61f07dbc110b986cafef436e04ad045578c3457efc993373beaaf307a72ba3fa
semantic_inventory:
  - claim_key: CLAIM-07951236837EDD28
    claim_text: The core must read the closes of an instrument and their price checks once for a list of fiefs and once for a round of the drawdown watch, only for instruments the fiefs held, and must keep none of them for the next
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 215
    subjects:
      - core.fief_closes_read
logic_claims:
  - CLAIM-07951236837EDD28
id: REQ-core-fief-closes-read-once
type: req
---
The core must read the closes of an instrument and their price checks once for a list of fiefs and once for a round of the drawdown watch, only for instruments the fiefs held, and must keep none of them for the next.

## Context

Every fief's value used to compare the whole price history of every instrument that has a second source, so a list of twenty fiefs took seconds and each round of the watch as much. This requirement is exploratory, for the author to confirm or change.

## Source

Coordinator session's message with a review of the fief's page, whose third point measured the time to list fiefs, under author decisions D-94, D-112 and D-246 in section 4 of docs/DESIGN.md, 2026-12-26