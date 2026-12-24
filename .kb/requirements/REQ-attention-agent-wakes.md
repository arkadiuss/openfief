---
title: The owner is told once of an agent that keeps failing, one that still runs after it was told to stop, and one that isn't told of everything any more
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-260
semantic_text: An agent that failed three wakes in a row, or as many as the install sets, has one attention item until a wake is done; an agent that still runs five minutes after it was told to stop has one until its wake has ended; a fief with events that were set aside has one that the owner resolves, and none while its agent still fails.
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
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ff8bbfc60577ae011473ab3c89af1dd095474e8dec76e6971fec14c9efbeb012
logic_claims:
  - CLAIM-BC2D61292DD35AE9
  - CLAIM-C3C4756595A22EDC
  - CLAIM-C5BD28AEE9D7275E
id: REQ-attention-agent-wakes
type: req
---
An agent that failed three wakes in a row, or as many as the install sets, has one attention item until a wake is done; an agent that still runs five minutes after it was told to stop has one until its wake has ended; a fief with events that were set aside has one that the owner resolves, and none while its agent still fails.

## Context

An agent works unattended, so the owner has to learn when nobody looks after a fief. This is a reading of D-260, not the author's words.

## Source

Author decision D-260 in section 4 of docs/DESIGN.md, the design session's readings of it, and the coordinator session's brief for the attention items of agent trading, 2026-12-24.