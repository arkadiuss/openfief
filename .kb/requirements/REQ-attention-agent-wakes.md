---
title: The owner is told once of an agent that keeps failing, one that still runs after it was told to stop, and one that isn't told of everything any more
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-260
semantic_text: An agent that failed three wakes in a row, or as many as the install sets, has one attention item until a wake is done; an agent that still runs five minutes after it was told to stop has one until its wake has ended; a fief with events that were set aside has one that the owner resolves, and none while its agent still fails; an active fief whose planned wake reached no agent for longer than a wake may take, or for which none could be planned for as long, has one until an agent is reached, and none while agents are switched off.
rationale: An agent works unattended, so the owner has to learn when nobody looks after a fief. This is a reading of D-260, not the author's words.
origin:
  kind: agent
  ref: Author decision D-260 in section 4 of docs/DESIGN.md, the design session's readings of it, and the coordinator session's brief for the attention items of agent trading, 2026-12-24
  recorded_at: '2026-12-24T22:30:37.151Z'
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
  - claim_key: CLAIM-F0BC2C03E660A81F
    claim_text: an active fief whose planned wake reached no agent for longer than a wake may take, or for which none could be planned for as long, has one until an agent is reached, and none while agents are switched off
    role: descriptive
    status: missing
    span:
      start: 328
      end: 533
    subjects:
      - attention.agent_wakes
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 1e147948cf0747e2f17c6695c2e368cf3998f161fca3991ec28cc4a6155fd7d4
logic_claims:
  - CLAIM-BC2D61292DD35AE9
  - CLAIM-C3C4756595A22EDC
  - CLAIM-C5BD28AEE9D7275E
  - CLAIM-F0BC2C03E660A81F
id: REQ-attention-agent-wakes
type: req
---
An agent that failed three wakes in a row, or as many as the install sets, has one attention item until a wake is done; an agent that still runs five minutes after it was told to stop has one until its wake has ended; a fief with events that were set aside has one that the owner resolves, and none while its agent still fails; an active fief whose planned wake reached no agent for longer than a wake may take, or for which none could be planned for as long, has one until an agent is reached, and none while agents are switched off.

## Context

An agent works unattended, so the owner has to learn when nobody looks after a fief. This is a reading of D-260, not the author's words.

## Source

Author decision D-260 in section 4 of docs/DESIGN.md, the design session's readings of it, and the coordinator session's brief for the attention items of agent trading, 2026-12-24.