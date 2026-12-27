---
title: An agent is asked to stop until it confirms it
status: open
firmness: exploratory
tags:
  - orchestration
  - decision:D-253
  - decision:D-275
semantic_text: The core must repeat a stop until the agent confirms it or the time to stop is over, must count only an agent whose plugin isn't installed as stopped without being asked, and must report every other as not stopped.
rationale: 'An agent that doesn''t stop in time ends its own process, so the first call may find nobody, and a wake that ended while its agent works would let a second one begin (D-275). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-59, D-253, D-260 and D-275 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26
  recorded_at: '2026-12-27T05:05:09.000Z'
semantic_inventory:
  - claim_key: CLAIM-D86ACB8BD8D3C2D8
    claim_text: The core must repeat a stop until the agent confirms it or the time to stop is over, must count only an agent whose plugin isn't installed as stopped without being asked, and must report every other as not stopped
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 213
    subjects:
      - orchestration.halt_order
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 0923cfd353be57b7818248b3898f0783725dea840e6673d338c7312d791c9252
logic_claims:
  - CLAIM-D86ACB8BD8D3C2D8
id: REQ-orchestration-agent-stop-asked
type: req
---
The core must repeat a stop until the agent confirms it or the time to stop is over, must count only an agent whose plugin isn't installed as stopped without being asked, and must report every other as not stopped.

## Context

An agent that doesn't stop in time ends its own process, so the first call may find nobody, and a wake that ended while its agent works would let a second one begin (D-275). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-59, D-253, D-260 and D-275 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26.