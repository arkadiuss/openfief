---
title: An agent is woken with the name of its wake alone
status: open
firmness: exploratory
tags:
  - orchestration
  - decision:D-253
  - decision:D-260
semantic_text: The core must tell an agent it wakes nothing but the wake's name, must take one that doesn't say it is awake within a minute as not started, and must keep of a failure only its code, never the agent's text.
rationale: 'The agent reads the rest in a call that the core can refuse, so a call that arrives late starts nothing (D-275), and a text of an agent''s may hold the owner''s data (GR-12). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-59, D-253, D-260 and D-275 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26
  recorded_at: '2026-12-27T05:05:09.000Z'
semantic_inventory:
  - claim_key: CLAIM-DFB02E77459A56D8
    claim_text: The core must tell an agent it wakes nothing but the wake's name, must take one that doesn't say it is awake within a minute as not started, and must keep of a failure only its code, never the agent's text
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 205
    subjects:
      - orchestration.first_word
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 843a406057559235d88d0b4911741800681cfa6fc6c21bbadd3e8103dfc2aa0d
logic_claims:
  - CLAIM-DFB02E77459A56D8
id: REQ-orchestration-agent-reached
type: req
---
The core must tell an agent it wakes nothing but the wake's name, must take one that doesn't say it is awake within a minute as not started, and must keep of a failure only its code, never the agent's text.

## Context

The agent reads the rest in a call that the core can refuse, so a call that arrives late starts nothing (D-275), and a text of an agent's may hold the owner's data (GR-12). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-59, D-253, D-260 and D-275 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26.