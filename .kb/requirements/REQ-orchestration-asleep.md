---
title: No agent is woken while agents are switched off, the core doesn't enforce agents' permissions with SpiceDB, a kill stands over the agent or its fief isn't active, nor while any of these isn't known
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-212
  - decision:D-239
  - decision:D-260
  - decision:D-261
  - decision:D-275
semantic_text: No agent is woken while agents are switched off, the core doesn't enforce agents' permissions with SpiceDB, a kill stands over the agent or its fief isn't active, nor while any of these isn't known; this is asked before a wake is recorded and again before it starts; while one of them holds, scheduled wakes are skipped, for a switch or missing permissions only once they are later than one waits for prices, and events go with the next wake without causing one; while one isn't known, both wait; an agent that runs is stopped once agents are known to be switched off or its permissions no longer to be enforced with SpiceDB, and its wake ends as failed for that.
rationale: Clearing a kill re-activates nothing, so what piled up behind it must not start an agent either.
origin:
  kind: agent
  ref: Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24
  recorded_at: '2026-12-24T15:45:06.741Z'
semantic_inventory:
  - claim_key: CLAIM-59416EC045080688
    claim_text: No agent is woken while agents are switched off, the core doesn't enforce agents' permissions with SpiceDB, a kill stands over the agent or its fief isn't active, nor while any of these isn't known
    role: descriptive
    status: missing
    span:
      start: 0
      end: 197
    subjects:
      - orchestration.asleep
  - claim_key: CLAIM-C9F8280A137FAE33
    claim_text: this is asked before a wake is recorded and again before it starts
    role: normative
    status: ontology_gap
    span:
      start: 199
      end: 265
    subjects:
      - orchestration.asleep
  - claim_key: CLAIM-A68F3D9E23EDB022
    claim_text: while one of them holds, scheduled wakes are skipped, for a switch or missing permissions only once they are later than one waits for prices, and events go with the next wake without causing one
    role: descriptive
    status: missing
    span:
      start: 267
      end: 461
    subjects:
      - orchestration.asleep
  - claim_key: CLAIM-1468E10092A3A979
    claim_text: while one isn't known, both wait
    role: descriptive
    status: missing
    span:
      start: 463
      end: 495
    subjects:
      - orchestration.asleep
  - claim_key: CLAIM-7200CACCF8598A5D
    claim_text: an agent that runs is stopped once agents are known to be switched off or its permissions no longer to be enforced with SpiceDB, and its wake ends as failed for that
    role: descriptive
    status: missing
    span:
      start: 497
      end: 662
    subjects:
      - orchestration.asleep
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e2e7c336dc0e85680d0ae6d8b1810e9891fdc29b969319a3163d2d0c2bbecd3e
logic_claims:
  - CLAIM-59416EC045080688
  - CLAIM-C9F8280A137FAE33
  - CLAIM-A68F3D9E23EDB022
  - CLAIM-1468E10092A3A979
  - CLAIM-7200CACCF8598A5D
id: REQ-orchestration-asleep
type: req
---
No agent is woken while agents are switched off, the core doesn't enforce agents' permissions with SpiceDB, a kill stands over the agent or its fief isn't active, nor while any of these isn't known; this is asked before a wake is recorded and again before it starts; while one of them holds, scheduled wakes are skipped, for a switch or missing permissions only once they are later than one waits for prices, and events go with the next wake without causing one; while one isn't known, both wait; an agent that runs is stopped once agents are known to be switched off or its permissions no longer to be enforced with SpiceDB, and its wake ends as failed for that.

## Context

Clearing a kill re-activates nothing, so what piled up behind it must not start an agent either.

## Source

Author decisions D-212, D-239, D-260, D-261 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the first slice of orchestration, 2026-12-24.

## Notes

What it says beyond the decisions' own words is a reading of D-260 and D-212 by the design session, not the author's words.