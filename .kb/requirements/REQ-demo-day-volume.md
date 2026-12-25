---
title: A demo price has a synthetic volume that never changes
status: open
firmness: exploratory
tags:
  - demo
  - decision:D-68
  - decision:D-273
origin:
  kind: agent
  ref: Author decisions D-68, D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24
  recorded_at: '2026-12-24T18:33:48.663Z'
semantic_text: Every synthetic price of the demo has a volume above zero; a day's volume depends on the seed, the instrument and the day alone; a day's volume is drawn apart from the prices; no price differs for the volume drawn with it.
rationale: A demo that is loaded again must show what it showed before, and the minimum-liquidity rule needs volumes to work on.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e73d653a92ff5d0abd2fde1184503ffa85fc6f94b1fa6bb21ed053be2cf5a617
semantic_inventory:
  - claim_key: CLAIM-E342B89CB24CB6BF
    claim_text: Every synthetic price of the demo has a volume above zero
    role: descriptive
    status: missing
    span:
      start: 0
      end: 57
    subjects:
      - demo.day_volume
  - claim_key: CLAIM-72C0A7427BEE69BC
    claim_text: a day's volume depends on the seed, the instrument and the day alone
    role: descriptive
    status: missing
    span:
      start: 59
      end: 127
    subjects:
      - demo.day_volume
  - claim_key: CLAIM-BF1109CC7C14B860
    claim_text: a day's volume is drawn apart from the prices
    role: exception
    status: missing
    span:
      start: 129
      end: 174
    subjects:
      - demo.day_volume
  - claim_key: CLAIM-DCB852856A251F15
    claim_text: no price differs for the volume drawn with it
    role: descriptive
    status: missing
    span:
      start: 176
      end: 221
    subjects:
      - demo.day_volume
logic_claims:
  - CLAIM-E342B89CB24CB6BF
  - CLAIM-72C0A7427BEE69BC
  - CLAIM-BF1109CC7C14B860
  - CLAIM-DCB852856A251F15
id: REQ-demo-day-volume
type: req
---
Every synthetic price of the demo has a volume above zero; a day's volume depends on the seed, the instrument and the day alone; a day's volume is drawn apart from the prices; no price differs for the volume drawn with it.

## Context

A demo that is loaded again must show what it showed before, and the minimum-liquidity rule needs volumes to work on. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-68, D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24.