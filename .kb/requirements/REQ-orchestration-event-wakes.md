---
title: Fills, decided approvals, denied intents, price triggers and the reader's notes wake a fief's agent at most as often a day as its cap says, three by default
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-260
semantic_text: Fills, decided approvals, denied intents, price triggers and the reader's notes wake a fief's agent at most as often a day as its cap says, three by default; scheduled wakes and the wake of a fief that became active don't count; one wake takes the events no other took, 50 at most, and the rest goes with the next wake; an event over the cap wakes nobody and goes with the next wake; an event delivered again changes nothing; a lease breach and a kill wake nobody; an event that three wakes failed or timed out with is set aside and no wake takes it any more; a wake whose agent never started, or whose core was lost, counts against no event.
rationale: An agent that wakes on each of many fills would spend without bound, and an event it is never told of would leave it working from a wrong picture.
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260 as approved on 2026-12-25, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the wake of a fief that becomes active, 2026-12-25
  recorded_at: '2026-12-25T11:52:05.000Z'
semantic_inventory:
  - claim_key: CLAIM-7A3927F4D2524AE8
    claim_text: Fills, decided approvals, denied intents, price triggers and the reader's notes wake a fief's agent at most as often a day as its cap says, three by default
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 156
    subjects:
      - orchestration.event_wakes
  - claim_key: CLAIM-C7262863B61DD0F5
    claim_text: scheduled wakes and the wake of a fief that became active don't count
    role: descriptive
    status: missing
    span:
      start: 158
      end: 227
    subjects:
      - orchestration.event_wakes
  - claim_key: CLAIM-91AA8CAE408CA362
    claim_text: one wake takes the events no other took, 50 at most, and the rest goes with the next wake
    role: descriptive
    status: missing
    span:
      start: 229
      end: 318
    subjects:
      - orchestration.event_wakes
  - claim_key: CLAIM-66C26AA061F9CC4D
    claim_text: an event over the cap wakes nobody and goes with the next wake
    role: descriptive
    status: missing
    span:
      start: 320
      end: 382
    subjects:
      - orchestration.event_wakes
  - claim_key: CLAIM-62FF5F153F87C3C1
    claim_text: an event delivered again changes nothing
    role: descriptive
    status: missing
    span:
      start: 384
      end: 424
    subjects:
      - orchestration.event_wakes
  - claim_key: CLAIM-BD3E43D3D58E38F2
    claim_text: a lease breach and a kill wake nobody
    role: descriptive
    status: missing
    span:
      start: 426
      end: 463
    subjects:
      - orchestration.event_wakes
  - claim_key: CLAIM-1703A116796D7922
    claim_text: an event that three wakes failed or timed out with is set aside and no wake takes it any more
    role: descriptive
    status: missing
    span:
      start: 465
      end: 558
    subjects:
      - orchestration.event_wakes
  - claim_key: CLAIM-A6FA1FB1A25A0807
    claim_text: a wake whose agent never started, or whose core was lost, counts against no event
    role: descriptive
    status: missing
    span:
      start: 560
      end: 641
    subjects:
      - orchestration.event_wakes
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 04d753d2d3fc6859e56d79c790ef8c4af2d3ab3ae6d017d84214bbd5889dce11
logic_claims:
  - CLAIM-7A3927F4D2524AE8
  - CLAIM-C7262863B61DD0F5
  - CLAIM-91AA8CAE408CA362
  - CLAIM-66C26AA061F9CC4D
  - CLAIM-62FF5F153F87C3C1
  - CLAIM-BD3E43D3D58E38F2
  - CLAIM-1703A116796D7922
  - CLAIM-A6FA1FB1A25A0807
id: REQ-orchestration-event-wakes
type: req
---
Fills, decided approvals, denied intents, price triggers and the reader's notes wake a fief's agent at most as often a day as its cap says, three by default; scheduled wakes and the wake of a fief that became active don't count; one wake takes the events no other took, 50 at most, and the rest goes with the next wake; an event over the cap wakes nobody and goes with the next wake; an event delivered again changes nothing; a lease breach and a kill wake nobody; an event that three wakes failed or timed out with is set aside and no wake takes it any more; a wake whose agent never started, or whose core was lost, counts against no event.

## Context

An agent that wakes on each of many fills would spend without bound, and an event it is never told of would leave it working from a wrong picture.

## Source

Author decisions D-212, D-239, D-260 as approved on 2026-12-25, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the wake of a fief that becomes active, 2026-12-25.