---
title: A fief's page names the image its agent runs and since when, or that none was seen running
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-307
origin:
  kind: agent
  ref: Author decisions D-229, D-236 and D-307 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-30T15:01:36.578Z'
semantic_text: A fief's page names the image its agent runs and since when; while no image was seen, the page of an open fief says so.
rationale: An upgrade needs no new approval, so the page is where the owner sees which agent holds the fief.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 18507f450527aff3b3d389c157e85cedd7367c8904595061a253db45df819ea2
semantic_inventory:
  - claim_key: CLAIM-1159DC6135219D9C
    claim_text: A fief's page names the image its agent runs and since when
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 59
    subjects:
      - ui.fief_agent_version
  - claim_key: CLAIM-4C0E643B36278AF0
    claim_text: while no image was seen, the page of an open fief says so
    role: descriptive
    status: missing
    span:
      start: 61
      end: 118
    subjects:
      - ui.fief_agent_version
logic_claims:
  - CLAIM-1159DC6135219D9C
  - CLAIM-4C0E643B36278AF0
id: REQ-ui-fief-agent-version
type: req
---
A fief's page names the image its agent runs and since when; while no image was seen, the page of an open fief says so.

## Context

An upgrade needs no new approval, so the page is where the owner sees which agent holds the fief. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-229, D-236 and D-307 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27.