---
title: An agent may act on its own fief and that fief's thesis and nothing else
status: open
firmness: exploratory
tags:
  - identity
  - agents
semantic_text: The authorization model must let an agent, named by its plugin instance, act on the fief it is leased and on that fief's thesis, and must let it do nothing else, and must let nobody but that agent act as it.
rationale: 'A relation is the only thing an agent has, so a missing check elsewhere finds no right to use. A fief that is over keeps no agent in the model. The owner doesn''t hold the agent''s permission either: an owner''s change goes through the owner''s own.'
origin:
  kind: agent
  ref: The coordinator session's brief on an agent's rights, 2026-12-24
  recorded_at: '2026-12-24T16:53:23.569Z'
semantic_inventory:
  - claim_key: CLAIM-B729EFAB9699A9EB
    claim_text: The authorization model must let an agent, named by its plugin instance, act on the fief it is leased and on that fief's thesis, and must let it do nothing else, and must let nobody but that agent act as it
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 206
    subjects:
      - identity.agent_rights
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 22e05fdd5142d1a76c68227557c1a29db0867534c4bcfe85b4004a5f58d5f052
logic_claims:
  - CLAIM-B729EFAB9699A9EB
id: REQ-identity-agent-rights
type: req
---
The authorization model must let an agent, named by its plugin instance, act on the fief it is leased and on that fief's thesis, and must let it do nothing else, and must let nobody but that agent act as it.

## Context

A relation is the only thing an agent has, so a missing check elsewhere finds no right to use. A fief that is over keeps no agent in the model. The owner doesn't hold the agent's permission either: an owner's change goes through the owner's own.

## Source

The coordinator session's brief, 2026-12-24, on D-163, D-261, D-212 and D-240: an agent is a principal of its own that may act on its own fief and thesis and nothing else, only under SpiceDB; a core on the grants table refuses to start any and says why; the toggle is off by default and unknown counts as off.