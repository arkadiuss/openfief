---
title: A day's price of a demo instrument depends on the demo's seed and the day alone
status: open
firmness: exploratory
tags:
  - demo
  - decision:D-161
  - decision:D-263
origin:
  kind: agent
  ref: Author decisions D-18, D-36, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's market, 2026-12-24
  recorded_at: '2026-12-24T14:21:50.124Z'
semantic_text: A day's price of a demo instrument depends on the demo's seed and the day alone; datasets of one seed made on different days agree on every price, mark and index reading of the days they share; the price of any later trading day can be had without a new dataset.
rationale: A price the demo has shown has to stay what it was when the demo is loaded again on a later day, or a visitor sees the past change.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ef408d6f69d30672f05fd06e4409df810240c5d18280fc7e60789024954f0dac
semantic_inventory:
  - claim_key: CLAIM-A56635EE6D921742
    claim_text: A day's price of a demo instrument depends on the demo's seed and the day alone
    role: descriptive
    status: missing
    span:
      start: 0
      end: 79
    subjects:
      - demo.day_price
  - claim_key: CLAIM-47DDE6C958CDDED4
    claim_text: datasets of one seed made on different days agree on every price, mark and index reading of the days they share
    role: descriptive
    status: missing
    span:
      start: 81
      end: 192
    subjects:
      - demo.day_price
  - claim_key: CLAIM-B15483CA03E9ACEE
    claim_text: the price of any later trading day can be had without a new dataset
    role: descriptive
    status: missing
    span:
      start: 194
      end: 261
    subjects:
      - demo.day_price
logic_claims:
  - CLAIM-A56635EE6D921742
  - CLAIM-47DDE6C958CDDED4
  - CLAIM-B15483CA03E9ACEE
id: REQ-demo-prices-fixed-by-day
type: req
---
A day's price of a demo instrument depends on the demo's seed and the day alone; datasets of one seed made on different days agree on every price, mark and index reading of the days they share; the price of any later trading day can be had without a new dataset.

## Context

A price the demo has shown has to stay what it was when the demo is loaded again on a later day, or a visitor sees the past change. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-18, D-36, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's market, 2026-12-24.