---
title: A scheduled wake starts once the prices of its trading day have arrived, and without them after a time limit
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-260
  - decision:D-212
semantic_text: A scheduled wake that is due starts once the prices of its trading day have arrived, and at the latest a set time after the close, four hours unless the install sets another; an agent woken without the prices is told so; prices that can't be asked for haven't arrived; events wake the agent meanwhile.
origin:
  kind: agent
  ref: The design session's readings of author decisions D-212 and D-260 in section 4 of docs/DESIGN.md, not the author's words, passed on by the coordinator session, 2026-12-24
  recorded_at: '2026-12-24T21:17:47.007Z'
rationale: A reading of D-260 and D-212, for the author to confirm.
semantic_inventory:
  - claim_key: CLAIM-C0245EE21CFB999E
    claim_text: A scheduled wake that is due starts once the prices of its trading day have arrived, and at the latest a set time after the close, four hours unless the install sets another
    role: exception
    status: ontology_gap
    span:
      start: 0
      end: 173
    subjects:
      - orchestration.wake_prices
  - claim_key: CLAIM-7ADAFDF3A89CC9A8
    claim_text: an agent woken without the prices is told so
    role: descriptive
    status: missing
    span:
      start: 175
      end: 219
    subjects:
      - orchestration.wake_prices
  - claim_key: CLAIM-873619043CB149F5
    claim_text: prices that can't be asked for haven't arrived
    role: normative
    status: missing
    span:
      start: 221
      end: 267
    subjects:
      - orchestration.wake_prices
  - claim_key: CLAIM-BD67B394EB443992
    claim_text: events wake the agent meanwhile
    role: descriptive
    status: missing
    span:
      start: 269
      end: 300
    subjects:
      - orchestration.wake_prices
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c20d54dc1866948c541e4cd57235ac3d5cbfc8669e77eb4be6c3054f994d2e4d
logic_claims:
  - CLAIM-C0245EE21CFB999E
  - CLAIM-7ADAFDF3A89CC9A8
  - CLAIM-873619043CB149F5
  - CLAIM-BD67B394EB443992
id: REQ-orchestration-wake-prices
type: req
---
A scheduled wake that is due starts once the prices of its trading day have arrived, and at the latest a set time after the close, four hours unless the install sets another; an agent woken without the prices is told so; prices that can't be asked for haven't arrived; events wake the agent meanwhile.

## Context

This is a reading of D-260 and D-212 by the design session, not the author's words.

## Source

The design session's readings of author decisions D-212 and D-260 in section 4 of docs/DESIGN.md, not the author's words, passed on by the coordinator session, 2026-12-24.