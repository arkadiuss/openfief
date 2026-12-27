---
title: A core that trades has the time to stop its agents
status: open
firmness: exploratory
tags:
  - core
  - decision:D-260
semantic_text: A core that trades must refuse to start with a shutdown timeout shorter than stopping an agent and storing the end of its wake take.
rationale: 'A wake the core couldn''t end stays running until it is overdue, and its fief gets no other meanwhile (D-260). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-59, D-253, D-260 and D-275 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26
  recorded_at: '2026-12-27T05:05:09.000Z'
semantic_inventory:
  - claim_key: CLAIM-FEC4E07F8604B1BF
    claim_text: A core that trades must refuse to start with a shutdown timeout shorter than stopping an agent and storing the end of its wake take
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 131
    subjects:
      - core.shutdown_floor
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7a9ab571ab25673cb6dad5b6b9429d739b605c8919e38cde58d95db430a41b12
logic_claims:
  - CLAIM-FEC4E07F8604B1BF
id: REQ-core-agent-stop-time
type: req
---
A core that trades must refuse to start with a shutdown timeout shorter than stopping an agent and storing the end of its wake take.

## Context

A wake the core couldn't end stays running until it is overdue, and its fief gets no other meanwhile (D-260). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-59, D-253, D-260 and D-275 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26.