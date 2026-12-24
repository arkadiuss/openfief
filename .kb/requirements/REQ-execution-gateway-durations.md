---
title: The gateway's durations have to fit together
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-247
  - decision:D-248
semantic_text: A reconciliation is stale after 15 minutes and an unexplained difference suspends a fief after 30 minutes, unless the owner sets another duration; no difference suspends a fief sooner than that; a schedule of comparisons slower than the staleness limit is refused, and so is a duration too short for what a call to the broker leaves behind.
rationale: The two durations are promises to the owner. A slower schedule would leave every fief unable to trade between comparisons.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, fifth round, after the author approved the wording of D-282, D-286 and D-287, 2026-12-24
  recorded_at: '2026-12-24T08:06:06.905Z'
semantic_inventory:
  - claim_key: CLAIM-6B26A515CE12360F
    claim_text: A reconciliation is stale after 15 minutes and an unexplained difference suspends a fief after 30 minutes, unless the owner sets another duration
    role: exception
    status: ontology_gap
    span:
      start: 0
      end: 145
    subjects:
      - execution.gateway_durations
  - claim_key: CLAIM-ADF48E514B1BE427
    claim_text: no difference suspends a fief sooner than that
    role: descriptive
    status: missing
    span:
      start: 147
      end: 193
    subjects:
      - execution.gateway_durations
  - claim_key: CLAIM-A2F0F9DA30C2C304
    claim_text: a schedule of comparisons slower than the staleness limit is refused, and so is a duration too short for what a call to the broker leaves behind
    role: descriptive
    status: missing
    span:
      start: 195
      end: 339
    subjects:
      - execution.gateway_durations
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 07a58a5c0e27d068cf9047116b0cb01a1ece81893ded9d8efb54c2fba0a6cc00
logic_claims:
  - CLAIM-6B26A515CE12360F
  - CLAIM-ADF48E514B1BE427
  - CLAIM-A2F0F9DA30C2C304
id: REQ-execution-gateway-durations
type: req
---
A reconciliation is stale after 15 minutes and an unexplained difference suspends a fief after 30 minutes, unless the owner sets another duration; no difference suspends a fief sooner than that; a schedule of comparisons slower than the staleness limit is refused, and so is a duration too short for what a call to the broker leaves behind.

## Context

The two durations are promises to the owner. A slower schedule would leave every fief unable to trade between comparisons.

## Source

> The settings refuse a schedule slower than the staleness limit.

The author's decision on the gateway's two durations, 2026-12-24, given in the coordinator session's brief.