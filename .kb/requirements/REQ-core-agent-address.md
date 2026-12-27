---
title: An agent is found in the cluster at each call
status: open
firmness: exploratory
tags:
  - core
  - decision:D-253
  - decision:D-275
semantic_text: The core must ask the cluster at each call where an agent's plugin is, and must tell a plugin that isn't installed from one that can't be found.
rationale: 'A watch that lags would take an agent that runs for uninstalled, which counts as stopped (D-275). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-59, D-253, D-260 and D-275 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26
  recorded_at: '2026-12-27T05:05:09.000Z'
semantic_inventory:
  - claim_key: CLAIM-4D2C534E3FE55512
    claim_text: The core must ask the cluster at each call where an agent's plugin is
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 69
    subjects:
      - core.plugin_whereabouts
  - claim_key: CLAIM-C8F472D66BA58F8C
    claim_text: must tell a plugin that isn't installed from one that can't be found
    role: normative
    status: ontology_gap
    span:
      start: 75
      end: 143
    subjects:
      - core.plugin_whereabouts
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 930dc6c67a910350d349ce74d47a31aaa35e064056e3820982dece91d8acecdd
logic_claims:
  - CLAIM-4D2C534E3FE55512
  - CLAIM-C8F472D66BA58F8C
id: REQ-core-agent-address
type: req
---
The core must ask the cluster at each call where an agent's plugin is, and must tell a plugin that isn't installed from one that can't be found.

## Context

A watch that lags would take an agent that runs for uninstalled, which counts as stopped (D-275). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-59, D-253, D-260 and D-275 in section 4 of docs/DESIGN.md and proto/openfief/agent/v1/agent.proto, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26.