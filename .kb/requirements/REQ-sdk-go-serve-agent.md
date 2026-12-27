---
title: The Go SDK runs an agent's wakes one at a time and ends them for certain
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-59
  - decision:D-253
  - decision:D-260
semantic_text: The Go SDK's agent server takes calls from the core alone, runs the agent's function only for a wake it could read from the core, one wake at a time and for as long as the wake lasts, ends it when the core stops it, its stream breaks or its time is up, ends the process when a wake that ended so goes on for more than 10 seconds, and passes no text of the agent's function on to the core or the log.
rationale: 'A stopped agent must not go on, one that hangs takes no other wake, and what an agent writes may quote the owner''s data. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-206, D-240, D-253, D-260 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the agent contract, 2026-12-26
  recorded_at: '2026-12-26T18:01:34.000Z'
semantic_inventory:
  - claim_key: CLAIM-79D903485CA6FB76
    claim_text: The Go SDK's agent server takes calls from the core alone, runs the agent's function only for a wake it could read from the core, one wake at a time and for as long as the wake lasts, ends it when the core stops it, its stream breaks or its time is up, ends the process when a wake that ended so goes on for more than 10 seconds, and passes no text of the agent's function on to the core or the log
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 398
    subjects:
      - sdk_go.serve_agent
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 954f89ccba8381ca43d16fb1d45151a184a0dda29965a2f0ef7cb21fee7b134f
logic_claims:
  - CLAIM-79D903485CA6FB76
id: REQ-sdk-go-serve-agent
type: req
---
The Go SDK's agent server takes calls from the core alone, runs the agent's function only for a wake it could read from the core, one wake at a time and for as long as the wake lasts, ends it when the core stops it, its stream breaks or its time is up, ends the process when a wake that ended so goes on for more than 10 seconds, and passes no text of the agent's function on to the core or the log.

## Context

A stopped agent must not go on, one that hangs takes no other wake, and what an agent writes may quote the owner's data. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-206, D-240, D-253, D-260 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the agent contract, 2026-12-26.