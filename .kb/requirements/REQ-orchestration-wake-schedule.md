---
title: A fief's agent wakes at the close of a trading day, weekly for a long-term thesis and every trading day for a short-term one, until the owner sets another schedule
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-260
semantic_text: A fief's agent wakes at the close of a trading day, weekly for a long-term thesis and every trading day for a short-term one, until the owner sets another schedule; a weekly wake is due on the weekday the agent could first be woken, or at the next close when the market is closed then; several missed wakes are one; while the trading calendar doesn't cover the time, no scheduled wake is due.
rationale: A wake costs model spend and may lead to trades, so a missed one is made up for once and none is guessed.
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24
  recorded_at: '2026-12-24T15:44:57.760Z'
semantic_inventory:
  - claim_key: CLAIM-E2619999D3A475B8
    claim_text: A fief's agent wakes at the close of a trading day, weekly for a long-term thesis and every trading day for a short-term one, until the owner sets another schedule
    role: descriptive
    status: missing
    span:
      start: 0
      end: 163
    subjects:
      - orchestration.wake_schedule
  - claim_key: CLAIM-A7E1F7452A9D1624
    claim_text: a weekly wake is due on the weekday the agent could first be woken, or at the next close when the market is closed then
    role: normative
    status: ontology_gap
    span:
      start: 165
      end: 284
    subjects:
      - orchestration.wake_schedule
  - claim_key: CLAIM-34FFF0440FCCE256
    claim_text: several missed wakes are one
    role: descriptive
    status: missing
    span:
      start: 286
      end: 314
    subjects:
      - orchestration.wake_schedule
  - claim_key: CLAIM-F4CFE2B4CE7C1200
    claim_text: while the trading calendar doesn't cover the time, no scheduled wake is due
    role: descriptive
    status: missing
    span:
      start: 316
      end: 391
    subjects:
      - orchestration.wake_schedule
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 74532899f09032465743650bf08a1536b650f44e6dbf8a0f701e9c86c4063006
logic_claims:
  - CLAIM-E2619999D3A475B8
  - CLAIM-A7E1F7452A9D1624
  - CLAIM-34FFF0440FCCE256
  - CLAIM-F4CFE2B4CE7C1200
id: REQ-orchestration-wake-schedule
type: req
---
A fief's agent wakes at the close of a trading day, weekly for a long-term thesis and every trading day for a short-term one, until the owner sets another schedule; a weekly wake is due on the weekday the agent could first be woken, or at the next close when the market is closed then; several missed wakes are one; while the trading calendar doesn't cover the time, no scheduled wake is due.

## Context

A wake costs model spend and may lead to trades, so a missed one is made up for once and none is guessed.

## Source

Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24.

## Notes

What it says beyond the decisions' own words is a reading of D-260 and D-212 by the design session, not the author's words.