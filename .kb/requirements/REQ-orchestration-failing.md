---
title: A fief whose agent failed three wakes in a row is named for the owner once, until a wake is done
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-260
  - decision:D-212
semantic_text: A fief is named for the owner once its agent failed in three wakes in a row, or as many as the install sets, with when that began; a wake that is done ends it; a wake that was stopped, skipped or cut short by the core, whose agent never started or whose core was lost, is neither.
origin:
  kind: agent
  ref: The design session's readings of author decisions D-212 and D-260 in section 4 of docs/DESIGN.md, not the author's words, passed on by the coordinator session, 2026-12-24
  recorded_at: '2026-12-24T21:17:50.592Z'
rationale: A reading of D-260 and D-212, for the author to confirm.
semantic_inventory:
  - claim_key: CLAIM-3170372A63194FFF
    claim_text: A fief is named for the owner once its agent failed in three wakes in a row, or as many as the install sets, with when that began
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 129
    subjects:
      - orchestration.failing
  - claim_key: CLAIM-1AB0A65379EEE8B4
    claim_text: a wake that is done ends it
    role: descriptive
    status: missing
    span:
      start: 131
      end: 158
    subjects:
      - orchestration.failing
  - claim_key: CLAIM-1DE274915C46277E
    claim_text: a wake that was stopped, skipped or cut short by the core, whose agent never started or whose core was lost, is neither
    role: descriptive
    status: missing
    span:
      start: 160
      end: 279
    subjects:
      - orchestration.failing
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: aa71cb8b9d6a167aa633707f1d39e9d0e7c46338e40dae424c63911abd65d413
logic_claims:
  - CLAIM-3170372A63194FFF
  - CLAIM-1AB0A65379EEE8B4
  - CLAIM-1DE274915C46277E
id: REQ-orchestration-failing
type: req
---
A fief is named for the owner once its agent failed in three wakes in a row, or as many as the install sets, with when that began; a wake that is done ends it; a wake that was stopped, skipped or cut short by the core, whose agent never started or whose core was lost, is neither.

## Context

This is a reading of D-260 and D-212 by the design session, not the author's words.

## Source

The design session's readings of author decisions D-212 and D-260 in section 4 of docs/DESIGN.md, not the author's words, passed on by the coordinator session, 2026-12-24.