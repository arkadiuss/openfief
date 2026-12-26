---
title: The owner is told once of an agent that keeps failing, one that still runs after it was told to stop, and one that isn't told of everything any more
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-260
semantic_text: An agent that failed three wakes in a row, or as many as the install sets, has one attention item until a wake is done; an agent that still runs five minutes after it was told to stop has one until its wake has ended; a fief with events that were set aside has one that the owner resolves, and none while its agent still fails; an active fief whose planned wake reached no agent for longer than a wake may take, or for which none could be planned for as long, or whose last three wakes, or as many as the install sets, reached no agent, or whose records make no sense, has one until an agent is reached, and none while agents are switched off.
rationale: An agent works unattended, so the owner has to learn when nobody looks after a fief. This is a reading of D-260, not the author's words.
origin:
  kind: agent
  ref: Author decision D-260 in section 4 of docs/DESIGN.md, with the coordinator session's review finding on fiefs whose records can't be read, 2026-12-25
  recorded_at: '2026-12-26T00:48:57.000Z'
semantic_inventory:
  - claim_key: CLAIM-BC2D61292DD35AE9
    claim_text: An agent that failed three wakes in a row, or as many as the install sets, has one attention item until a wake is done
    role: descriptive
    status: missing
    span:
      start: 0
      end: 118
    subjects:
      - attention.agent_wakes
  - claim_key: CLAIM-C3C4756595A22EDC
    claim_text: an agent that still runs five minutes after it was told to stop has one until its wake has ended
    role: descriptive
    status: missing
    span:
      start: 120
      end: 216
    subjects:
      - attention.agent_wakes
  - claim_key: CLAIM-C5BD28AEE9D7275E
    claim_text: a fief with events that were set aside has one that the owner resolves, and none while its agent still fails
    role: descriptive
    status: missing
    span:
      start: 218
      end: 326
    subjects:
      - attention.agent_wakes
  - claim_key: CLAIM-1C7487AC4EB04052
    claim_text: an active fief whose planned wake reached no agent for longer than a wake may take, or for which none could be planned for as long, or whose last three wakes, or as many as the install sets, reached no agent, or whose records make no sense, has one until an agent is reached, and none while agents are switched off
    role: descriptive
    status: missing
    span:
      start: 328
      end: 642
    subjects:
      - attention.agent_wakes
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e04fcf81d895d4ca929458794c477ea1ac5782385c9c48c7824ec5f3d3c55c6c
logic_claims:
  - CLAIM-BC2D61292DD35AE9
  - CLAIM-C3C4756595A22EDC
  - CLAIM-C5BD28AEE9D7275E
  - CLAIM-1C7487AC4EB04052
id: REQ-attention-agent-wakes
type: req
---
An agent that failed three wakes in a row, or as many as the install sets, has one attention item until a wake is done; an agent that still runs five minutes after it was told to stop has one until its wake has ended; a fief with events that were set aside has one that the owner resolves, and none while its agent still fails; an active fief whose planned wake reached no agent for longer than a wake may take, or for which none could be planned for as long, or whose last three wakes, or as many as the install sets, reached no agent, or whose records make no sense, has one until an agent is reached, and none while agents are switched off.

## Context

An agent works unattended, so the owner has to learn when nobody looks after a fief. This is a reading of D-260, not the author's words.

## Source

Author decision D-260 in section 4 of docs/DESIGN.md, with the coordinator session's review finding on fiefs whose records can't be read, 2026-12-25.