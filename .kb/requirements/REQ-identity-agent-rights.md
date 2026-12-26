---
title: An agent may act on its own fief and the version of its thesis it follows and nothing else
status: open
firmness: exploratory
tags:
  - identity
  - agents
semantic_text: The authorization model must let an agent, named by its plugin instance, act on the fief it is leased and on the version of the thesis which that fief follows now, and must let it do nothing else, and must let nobody but that agent act as it.
rationale: 'A relation is the only thing an agent has, so a missing check elsewhere finds no right to use. Two fiefs may be for one thesis, so a right to the thesis itself would show one agent what was written for the other. A fief that is over keeps no agent in the model. The owner doesn''t hold the agent''s permission either: an owner''s change goes through the owner''s own.'
origin:
  kind: agent
  ref: The coordinator session's brief on a fief's thesis versions, 2026-12-24
  recorded_at: '2026-12-25T12:14:23.863Z'
semantic_inventory:
  - claim_key: CLAIM-83FFA51CC14C001B
    claim_text: The authorization model must let an agent, named by its plugin instance, act on the fief it is leased and on the version of the thesis which that fief follows now, and must let it do nothing else, and must let nobody but that agent act as it
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 241
    subjects:
      - identity.agent_rights
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 54c9d4ee9308fbe7efa15890c270b110276a2fd10bc46e2c1563966a68ae5d7f
logic_claims:
  - CLAIM-83FFA51CC14C001B
id: REQ-identity-agent-rights
type: req
---
The authorization model must let an agent, named by its plugin instance, act on the fief it is leased and on the version of the thesis which that fief follows now, and must let it do nothing else, and must let nobody but that agent act as it.

## Context

A relation is the only thing an agent has, so a missing check elsewhere finds no right to use. Two fiefs may be for one thesis, so a right to the thesis itself would show one agent what was written for the other. A fief that is over keeps no agent in the model. The owner doesn't hold the agent's permission either: an owner's change goes through the owner's own.

## Source

The design session's answer, relayed by the coordinator session, 2026-12-24, and not yet seen by the author: the relation runs from a fief to a version of its thesis; a viewer with a thesis grant reads the versions the fiefs of that grant's account follow or followed, open or closed; an agent reads the version its fief follows now and nothing of the thesis as a whole; a version no fief has followed is the owner's alone; a closed fief keeps its links. It follows D-163, D-261, D-212 and D-240.