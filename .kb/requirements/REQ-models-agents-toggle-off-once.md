---
title: An Agents toggle stored before agents ran is turned off once
status: open
firmness: exploratory
tags:
  - models
  - agents
  - decision:D-212
semantic_text: The first version that runs agents must turn off, once, an Agents toggle that an earlier version stored as on, and must leave every other toggle as it was.
rationale: 'A stored "on" would start agents that the owner didn''t ask for. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-212, D-256, D-261, D-300 and D-307 in section 4 of docs/DESIGN.md, with the coordinator session's brief on releasing the agents, 2026-12-31, and the author's answer of 2026-12-31 that the demo's played history may turn on the switch and the Ask box's toggle stays the owner's
  recorded_at: '2026-12-31T19:36:13.000Z'
semantic_inventory:
  - claim_key: CLAIM-FB7CCF0A18D5C1F1
    claim_text: The first version that runs agents must turn off, once, an Agents toggle that an earlier version stored as on, and must leave every other toggle as it was
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 154
    subjects:
      - models.agents_toggle_at_release
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8be05667d1ab6560525d40c768593e975e72e78ba0762e7368044f4be8eea92c
logic_claims:
  - CLAIM-FB7CCF0A18D5C1F1
id: REQ-models-agents-toggle-off-once
type: req
---
The first version that runs agents must turn off, once, an Agents toggle that an earlier version stored as on, and must leave every other toggle as it was.

## Context

A stored "on" would start agents that the owner didn't ask for. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Why this changed

Agents run from this version on, so their toggle can be turned on now and refusing it no longer protects anyone. What is left to guard against is an "on" that an earlier version stored before it did anything.

## Source

Author decisions D-212, D-256, D-261, D-300 and D-307 in section 4 of docs/DESIGN.md, with the coordinator session's brief on releasing the agents, 2026-12-31, and the author's answer of 2026-12-31 that the demo's played history may turn on the switch and the Ask box's toggle stays the owner's.