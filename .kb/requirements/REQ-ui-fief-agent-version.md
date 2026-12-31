---
title: A fief's page names the image its agent runs or ran last, or that none was seen running
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-307
origin:
  kind: agent
  ref: Author decisions D-229, D-236 and D-307 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-30T17:25:25.437Z'
semantic_text: A fief's page names the image its agent runs and since when, or once the agent was uninstalled the image it ran last; while nobody can tell whether it was, the page names the image and claims neither; while no image was seen, the page of an open fief says so.
rationale: An upgrade needs no new approval, so the page is where the owner sees which agent holds the fief.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: eadd043cd0c7dc3dc4eaf5588d65afe57a1c917a10ffd68ece5ac7e5d44c46e0
semantic_inventory:
  - claim_key: CLAIM-7B195DE684E37F65
    claim_text: A fief's page names the image its agent runs and since when, or once the agent was uninstalled the image it ran last
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 116
    subjects:
      - ui.fief_agent_version
  - claim_key: CLAIM-8E4174197D472BB6
    claim_text: while nobody can tell whether it was, the page names the image and claims neither
    role: descriptive
    status: missing
    span:
      start: 118
      end: 199
    subjects:
      - ui.fief_agent_version
  - claim_key: CLAIM-4C0E643B36278AF0
    claim_text: while no image was seen, the page of an open fief says so
    role: descriptive
    status: missing
    span:
      start: 201
      end: 258
    subjects:
      - ui.fief_agent_version
logic_claims:
  - CLAIM-7B195DE684E37F65
  - CLAIM-8E4174197D472BB6
  - CLAIM-4C0E643B36278AF0
id: REQ-ui-fief-agent-version
type: req
---
A fief's page names the image its agent runs and since when, or once the agent was uninstalled the image it ran last; while nobody can tell whether it was, the page names the image and claims neither; while no image was seen, the page of an open fief says so.

## Context

An upgrade needs no new approval, so the page is where the owner sees which agent holds the fief. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-229, D-236 and D-307 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27.