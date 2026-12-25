---
title: A kill over a running agent and switching agents off stop its wake and refuse its every call; a suspension does neither; no wake lasts longer than its limit
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-260
  - decision:D-212
  - decision:D-275
semantic_text: A kill stops the wakes of the agents in its scope and no other, also when it comes while an agent is being started or while no core runs, and when the owner has cleared it since, but not when it was cleared before the agent started; an agent whose fief is revoked or closed is stopped; switching agents off stops every wake; from the moment a kill stands, agents are off or the fief is over, and after a kill that was cleared since, every call of the agent to a model, a tool or with an intent is refused, also one that was on its way; a suspension stops no wake; an agent works 30 minutes in one wake at most unless the install sets another limit.
origin:
  kind: agent
  ref: The design session's readings of author decisions D-212 and D-260 in section 4 of docs/DESIGN.md, not the author's words, passed on by the coordinator session, 2026-12-24
  recorded_at: '2026-12-24T21:17:43.397Z'
rationale: A reading of D-260 and D-212, for the author to confirm.
semantic_inventory:
  - claim_key: CLAIM-532E818245E375AB
    claim_text: A kill stops the wakes of the agents in its scope and no other, also when it comes while an agent is being started or while no core runs, and when the owner has cleared it since, but not when it was cleared before the agent started
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 231
    subjects:
      - orchestration.stopping
  - claim_key: CLAIM-03C0DB97F466346A
    claim_text: an agent whose fief is revoked or closed is stopped
    role: descriptive
    status: missing
    span:
      start: 233
      end: 284
    subjects:
      - orchestration.stopping
  - claim_key: CLAIM-57CF5AA8A5BF5C5D
    claim_text: switching agents off stops every wake
    role: descriptive
    status: missing
    span:
      start: 286
      end: 323
    subjects:
      - orchestration.stopping
  - claim_key: CLAIM-EBC31C81EF1D2FCE
    claim_text: from the moment a kill stands, agents are off or the fief is over, and after a kill that was cleared since, every call of the agent to a model, a tool or with an intent is refused, also one that was on its way
    role: descriptive
    status: missing
    span:
      start: 325
      end: 534
    subjects:
      - orchestration.stopping
  - claim_key: CLAIM-0E607F4D64DD11C7
    claim_text: a suspension stops no wake
    role: descriptive
    status: missing
    span:
      start: 536
      end: 562
    subjects:
      - orchestration.stopping
  - claim_key: CLAIM-22D04CEBA392128F
    claim_text: an agent works 30 minutes in one wake at most unless the install sets another limit
    role: exception
    status: ontology_gap
    span:
      start: 564
      end: 647
    subjects:
      - orchestration.stopping
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 3a685f5b2c2dc78294257c36b5e06de48d1c838f22a30859abd34511fb8a1e5f
logic_claims:
  - CLAIM-532E818245E375AB
  - CLAIM-03C0DB97F466346A
  - CLAIM-57CF5AA8A5BF5C5D
  - CLAIM-EBC31C81EF1D2FCE
  - CLAIM-0E607F4D64DD11C7
  - CLAIM-22D04CEBA392128F
id: REQ-orchestration-stopping
type: req
---
A kill stops the wakes of the agents in its scope and no other, also when it comes while an agent is being started or while no core runs, and when the owner has cleared it since, but not when it was cleared before the agent started; an agent whose fief is revoked or closed is stopped; switching agents off stops every wake; from the moment a kill stands, agents are off or the fief is over, and after a kill that was cleared since, every call of the agent to a model, a tool or with an intent is refused, also one that was on its way; a suspension stops no wake; an agent works 30 minutes in one wake at most unless the install sets another limit.

## Context

This is a reading of D-260 and D-212 by the design session, not the author's words.

## Source

The design session's readings of author decisions D-212 and D-260 in section 4 of docs/DESIGN.md, not the author's words, passed on by the coordinator session, 2026-12-24.