---
title: Fills, decided approvals, denied intents, price triggers and the reader's notes wake a fief's agent at most as often a day as its cap says, three by default
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-260
semantic_text: Fills, decided approvals, denied intents, price triggers and the reader's notes wake a fief's agent at most as often a day as its cap says, three by default; scheduled wakes and wakes for the owner's feedback don't count; one wake takes the events no other took, 50 at most with the owner's feedback first, and the rest goes with the next wake; an event over the cap wakes nobody and goes with the next wake; an event delivered again changes nothing; a lease breach and a kill wake nobody; an event that three wakes failed or timed out with is set aside and no wake takes it any more, but for the owner's feedback, which goes with every wake until one is done; a wake whose agent never started, or whose core was lost, counts against no event.
rationale: An agent that wakes on each of many fills would spend without bound, and an event it is never told of would leave it working from a wrong picture.
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24
  recorded_at: '2026-12-24T15:45:02.639Z'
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
  - claim_key: CLAIM-53FCE743E320AF11
    claim_text: scheduled wakes and wakes for the owner's feedback don't count
    role: descriptive
    status: missing
    span:
      start: 158
      end: 220
    subjects:
      - orchestration.event_wakes
  - claim_key: CLAIM-8F70A995E7610F5B
    claim_text: one wake takes the events no other took, 50 at most with the owner's feedback first, and the rest goes with the next wake
    role: descriptive
    status: missing
    span:
      start: 222
      end: 343
    subjects:
      - orchestration.event_wakes
  - claim_key: CLAIM-66C26AA061F9CC4D
    claim_text: an event over the cap wakes nobody and goes with the next wake
    role: descriptive
    status: missing
    span:
      start: 345
      end: 407
    subjects:
      - orchestration.event_wakes
  - claim_key: CLAIM-62FF5F153F87C3C1
    claim_text: an event delivered again changes nothing
    role: descriptive
    status: missing
    span:
      start: 409
      end: 449
    subjects:
      - orchestration.event_wakes
  - claim_key: CLAIM-BD3E43D3D58E38F2
    claim_text: a lease breach and a kill wake nobody
    role: descriptive
    status: missing
    span:
      start: 451
      end: 488
    subjects:
      - orchestration.event_wakes
  - claim_key: CLAIM-731669237B256F60
    claim_text: an event that three wakes failed or timed out with is set aside and no wake takes it any more, but for the owner's feedback, which goes with every wake until one is done
    role: descriptive
    status: missing
    span:
      start: 490
      end: 659
    subjects:
      - orchestration.event_wakes
  - claim_key: CLAIM-A6FA1FB1A25A0807
    claim_text: a wake whose agent never started, or whose core was lost, counts against no event
    role: descriptive
    status: missing
    span:
      start: 661
      end: 742
    subjects:
      - orchestration.event_wakes
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 409ef74f9cee408de30ddcf64040ced6d0929eb57db0c65401607afaef4088d6
logic_claims:
  - CLAIM-7A3927F4D2524AE8
  - CLAIM-53FCE743E320AF11
  - CLAIM-8F70A995E7610F5B
  - CLAIM-66C26AA061F9CC4D
  - CLAIM-62FF5F153F87C3C1
  - CLAIM-BD3E43D3D58E38F2
  - CLAIM-731669237B256F60
  - CLAIM-A6FA1FB1A25A0807
id: REQ-orchestration-event-wakes
type: req
---
Fills, decided approvals, denied intents, price triggers and the reader's notes wake a fief's agent at most as often a day as its cap says, three by default; scheduled wakes and wakes for the owner's feedback don't count; one wake takes the events no other took, 50 at most with the owner's feedback first, and the rest goes with the next wake; an event over the cap wakes nobody and goes with the next wake; an event delivered again changes nothing; a lease breach and a kill wake nobody; an event that three wakes failed or timed out with is set aside and no wake takes it any more, but for the owner's feedback, which goes with every wake until one is done; a wake whose agent never started, or whose core was lost, counts against no event.

## Context

An agent that wakes on each of many fills would spend without bound, and an event it is never told of would leave it working from a wrong picture.

## Source

Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24.

## Notes

What it says beyond the decisions' own words is a reading of D-260 and D-212 by the design session, not the author's words.