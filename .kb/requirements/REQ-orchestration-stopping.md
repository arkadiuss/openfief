---
title: A kill over a running agent and switching agents off stop its wake and refuse its every call; a suspension does neither; no wake lasts longer than its limit
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-260
  - decision:D-212
  - decision:D-275
semantic_text: A kill stops the wakes of the agents in its scope and no other, also when it comes while an agent is being started or while no core runs, and when the owner has cleared it since, but not when it was cleared before the agent started; an agent whose fief is revoked or closed is stopped; switching agents off stops every wake; from the moment a kill stands, agents are off or the fief isn't active, and after a kill that was cleared since, every call of the agent to a model, a tool or with an intent is refused, also one that was on its way; a suspension stops no wake and only refuses the calls; an agent works 30 minutes in one wake at most unless the install sets another limit.
origin:
  kind: agent
  ref: Author decisions D-239 and D-260 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T01:21:26.000Z'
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
  - claim_key: CLAIM-7293594243EEF9CD
    claim_text: from the moment a kill stands, agents are off or the fief isn't active, and after a kill that was cleared since, every call of the agent to a model, a tool or with an intent is refused, also one that was on its way
    role: descriptive
    status: missing
    span:
      start: 325
      end: 539
    subjects:
      - orchestration.stopping
  - claim_key: CLAIM-75A29DC98D05A620
    claim_text: a suspension stops no wake and only refuses the calls
    role: descriptive
    status: missing
    span:
      start: 541
      end: 594
    subjects:
      - orchestration.stopping
  - claim_key: CLAIM-22D04CEBA392128F
    claim_text: an agent works 30 minutes in one wake at most unless the install sets another limit
    role: exception
    status: ontology_gap
    span:
      start: 596
      end: 679
    subjects:
      - orchestration.stopping
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ca1a5c46ef05daa7fa8245b05a7e2acc33bbe4aa2ab74d19df09e802be10b2f2
logic_claims:
  - CLAIM-532E818245E375AB
  - CLAIM-03C0DB97F466346A
  - CLAIM-57CF5AA8A5BF5C5D
  - CLAIM-7293594243EEF9CD
  - CLAIM-75A29DC98D05A620
  - CLAIM-22D04CEBA392128F
id: REQ-orchestration-stopping
type: req
---
A kill stops the wakes of the agents in its scope and no other, also when it comes while an agent is being started or while no core runs, and when the owner has cleared it since, but not when it was cleared before the agent started; an agent whose fief is revoked or closed is stopped; switching agents off stops every wake; from the moment a kill stands, agents are off or the fief isn't active, and after a kill that was cleared since, every call of the agent to a model, a tool or with an intent is refused, also one that was on its way; a suspension stops no wake and only refuses the calls; an agent works 30 minutes in one wake at most unless the install sets another limit.

## Context

A reading of D-260 and D-212, for the author to confirm.

## Source

Author decisions D-239 and D-260 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26.