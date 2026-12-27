---
title: The agents' wakes receive an event of what happens to a fief in the transaction of the change
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-260
  - decision:D-275
semantic_text: The agents' wakes receive an event of a fief that became active, with the approval that did it, of a fill, by its intent and never by the broker's name for it, of an intent a rule denied, of the owner's answer to an agent's intent, of a suspension that no kill caused and, for every fief it reaches, of a kill, each in the transaction that publishes the change; a change whose event can't be stored isn't made, while one whose event can't be told is made and logged.
rationale: 'An agent that isn''t told of a fill or a denial acts on what is no longer so, and an event without its change would wake it for nothing. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-239 and D-260 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26
  recorded_at: '2026-12-27T01:21:26.000Z'
semantic_inventory:
  - claim_key: CLAIM-7920CB37C64199C8
    claim_text: The agents' wakes receive an event of a fief that became active, with the approval that did it, of a fill, by its intent and never by the broker's name for it, of an intent a rule denied, of the owner's answer to an agent's intent, of a suspension that no kill caused and, for every fief it reaches, of a kill, each in the transaction that publishes the change
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 360
    subjects:
      - core.agents_told
  - claim_key: CLAIM-88F2432020F86A57
    claim_text: a change whose event can't be stored isn't made, while one whose event can't be told is made and logged
    role: normative
    status: missing
    span:
      start: 362
      end: 465
    subjects:
      - core.agents_told
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f274e552043a943c57a2922426f6321e5ea2a5176265199b82087ca5f42ff478
logic_claims:
  - CLAIM-7920CB37C64199C8
  - CLAIM-88F2432020F86A57
id: REQ-core-agents-told
type: req
---
The agents' wakes receive an event of a fief that became active, with the approval that did it, of a fill, by its intent and never by the broker's name for it, of an intent a rule denied, of the owner's answer to an agent's intent, of a suspension that no kill caused and, for every fief it reaches, of a kill, each in the transaction that publishes the change; a change whose event can't be stored isn't made, while one whose event can't be told is made and logged.

## Context

An agent that isn't told of a fill or a denial acts on what is no longer so, and an event without its change would wake it for nothing. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-239 and D-260 in section 4 of docs/DESIGN.md, with the plan of the agent's service, agreed with the coordinator session, 2026-12-26.