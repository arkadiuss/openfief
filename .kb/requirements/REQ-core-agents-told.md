---
title: The agents' wakes receive an event of what happens to a fief in the transaction of the change
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-260
  - decision:D-275
semantic_text: The agents' wakes receive an event of a fief that became active, with the approval that did it, of a fill, of an intent a rule denied, of the owner's answer to an agent's intent, of a suspension that no kill caused and, for every fief it reaches, of a kill, each in the transaction that publishes the change; a change whose event can't be stored isn't made, while one whose event can't be told is made and logged.
rationale: 'An agent that isn''t told of a fill or a denial acts on what is no longer so, and an event without its change would wake it for nothing. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-242, D-244, D-260 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on what agents are told of, 2026-12-26
  recorded_at: '2026-12-26T03:42:10.000Z'
semantic_inventory:
  - claim_key: CLAIM-B24366431224A6C3
    claim_text: The agents' wakes receive an event of a fief that became active, with the approval that did it, of a fill, of an intent a rule denied, of the owner's answer to an agent's intent, of a suspension that no kill caused and, for every fief it reaches, of a kill, each in the transaction that publishes the change
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 307
    subjects:
      - core.agents_told
  - claim_key: CLAIM-88F2432020F86A57
    claim_text: a change whose event can't be stored isn't made, while one whose event can't be told is made and logged
    role: normative
    status: missing
    span:
      start: 309
      end: 412
    subjects:
      - core.agents_told
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a24150530404c061da3a1568849de669b119f74a6adb0b408086d2a72844f9f1
logic_claims:
  - CLAIM-B24366431224A6C3
  - CLAIM-88F2432020F86A57
id: REQ-core-agents-told
type: req
---
The agents' wakes receive an event of a fief that became active, with the approval that did it, of a fill, of an intent a rule denied, of the owner's answer to an agent's intent, of a suspension that no kill caused and, for every fief it reaches, of a kill, each in the transaction that publishes the change; a change whose event can't be stored isn't made, while one whose event can't be told is made and logged.

## Context

An agent that isn't told of a fill or a denial acts on what is no longer so, and an event without its change would wake it for nothing. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-242, D-244, D-260 and D-275 in section 4 of docs/DESIGN.md, with the coordinator session's brief on what agents are told of, 2026-12-26.