---
title: An agent's pod reaches the core alone and holds no Secret
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-206
  - decision:D-240
  - decision:D-253
semantic_text: A plugin with the agent capability has no other capability, reaches nothing but the core's plugin port, mounts no Secret and never asks for data tier T0; a manifest that asks for more is refused, and so is a workload that would allow more, whatever the grant approves.
rationale: 'The gateway holds an agent to its rules only while it is the agent''s one way to the outside. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-206, D-240, D-253 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the agent contract, 2026-12-26
  recorded_at: '2026-12-26T15:38:48.000Z'
semantic_inventory:
  - claim_key: CLAIM-1A528A751CD035C9
    claim_text: A plugin with the agent capability has no other capability, reaches nothing but the core's plugin port, mounts no Secret and never asks for data tier T0
    role: descriptive
    status: missing
    span:
      start: 0
      end: 152
    subjects:
      - plugins.agent_reach
  - claim_key: CLAIM-59F22CB6332A8A2C
    claim_text: a manifest that asks for more is refused, and so is a workload that would allow more, whatever the grant approves
    role: descriptive
    status: missing
    span:
      start: 154
      end: 267
    subjects:
      - plugins.agent_reach
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c70226c8de09da67574c62da96158c407c5760f85de6bccf3a01e5edd230088a
logic_claims:
  - CLAIM-1A528A751CD035C9
  - CLAIM-59F22CB6332A8A2C
id: REQ-plugins-agent-reaches-core-only
type: req
---
A plugin with the agent capability has no other capability, reaches nothing but the core's plugin port, mounts no Secret and never asks for data tier T0; a manifest that asks for more is refused, and so is a workload that would allow more, whatever the grant approves.

## Context

The gateway holds an agent to its rules only while it is the agent's one way to the outside. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-206, D-240, D-253 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the agent contract, 2026-12-26.