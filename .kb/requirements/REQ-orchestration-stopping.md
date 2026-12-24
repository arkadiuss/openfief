---
title: A kill over a running agent and switching agents off stop its wake and refuse its every call; a suspension does neither; no wake lasts longer than its limit
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-260
  - decision:D-212
  - decision:D-275
semantic_text: A kill stops the wakes of the agents in its scope and no other, also when it comes while an agent is being started or while no core runs, and when the owner has cleared it since; switching agents off stops every wake; from the moment a kill stands or agents are off, every call of the agent to a model, a tool or with an intent is refused, also one that was on its way; a suspension stops no wake; an agent works 30 minutes in one wake at most unless the install sets another limit.
origin:
  kind: agent
  ref: The design session's readings of author decisions D-212 and D-260 in section 4 of docs/DESIGN.md, not the author's words, passed on by the coordinator session, 2026-12-24
  recorded_at: '2026-12-24T21:17:43.397Z'
rationale: A reading of D-260 and D-212, for the author to confirm.
semantic_inventory:
  - claim_key: CLAIM-5997A1F39AB6978E
    claim_text: A kill stops the wakes of the agents in its scope and no other, also when it comes while an agent is being started or while no core runs, and when the owner has cleared it since
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 177
    subjects:
      - orchestration.stopping
  - claim_key: CLAIM-57CF5AA8A5BF5C5D
    claim_text: switching agents off stops every wake
    role: descriptive
    status: missing
    span:
      start: 179
      end: 216
    subjects:
      - orchestration.stopping
  - claim_key: CLAIM-7CA6FA2807552D1F
    claim_text: from the moment a kill stands or agents are off, every call of the agent to a model, a tool or with an intent is refused, also one that was on its way
    role: descriptive
    status: missing
    span:
      start: 218
      end: 368
    subjects:
      - orchestration.stopping
  - claim_key: CLAIM-0E607F4D64DD11C7
    claim_text: a suspension stops no wake
    role: descriptive
    status: missing
    span:
      start: 370
      end: 396
    subjects:
      - orchestration.stopping
  - claim_key: CLAIM-22D04CEBA392128F
    claim_text: an agent works 30 minutes in one wake at most unless the install sets another limit
    role: exception
    status: ontology_gap
    span:
      start: 398
      end: 481
    subjects:
      - orchestration.stopping
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2cd7c1c72432fc02c14cfac3e14f19cb3d25a662d33dad8a53b630f1faf57e93
logic_claims:
  - CLAIM-5997A1F39AB6978E
  - CLAIM-57CF5AA8A5BF5C5D
  - CLAIM-7CA6FA2807552D1F
  - CLAIM-0E607F4D64DD11C7
  - CLAIM-22D04CEBA392128F
id: REQ-orchestration-stopping
type: req
---
A kill stops the wakes of the agents in its scope and no other, also when it comes while an agent is being started or while no core runs, and when the owner has cleared it since; switching agents off stops every wake; from the moment a kill stands or agents are off, every call of the agent to a model, a tool or with an intent is refused, also one that was on its way; a suspension stops no wake; an agent works 30 minutes in one wake at most unless the install sets another limit.

## Context

This is a reading of D-260 and D-212 by the design session, not the author's words.

## Source

The design session's readings of author decisions D-212 and D-260 in section 4 of docs/DESIGN.md, not the author's words, passed on by the coordinator session, 2026-12-24.