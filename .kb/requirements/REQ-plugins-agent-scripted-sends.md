---
title: The scripted agent sends no intent twice and stops when none is taken
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-233
  - decision:D-253
semantic_text: The scripted agent must send an intent whose answer got lost again under the same ID, at most three times in all. It must end its wake as done once an intent or a call is refused because the fief takes none. It must send the 50 intents of burst without waiting for an answer. It must send nothing in a wake that only an event caused, unless its script is trade.
rationale: 'An agent that answers its own denials or repeats a refused intent would bury what the criteria look at. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-48, D-233, D-240, D-256, D-263 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the scripted agent, 2026-12-26
  recorded_at: '2026-12-26T21:59:45.000Z'
semantic_inventory:
  - claim_key: CLAIM-FA5932E5F60E079B
    claim_text: The scripted agent must send an intent whose answer got lost again under the same ID, at most three times in all
    role: normative
    status: missing
    span:
      start: 0
      end: 112
    subjects:
      - plugins.agent_scripted_sends
  - claim_key: CLAIM-A412C9035229C63E
    claim_text: It must end its wake as done once an intent or a call is refused because the fief takes none
    role: normative
    status: ontology_gap
    span:
      start: 114
      end: 206
    subjects:
      - plugins.agent_scripted_sends
  - claim_key: CLAIM-59B9489CC62C5EDA
    claim_text: It must send the 50 intents of burst without waiting for an answer
    role: normative
    status: ontology_gap
    span:
      start: 208
      end: 274
    subjects:
      - plugins.agent_scripted_sends
  - claim_key: CLAIM-D8B21F672C67BA69
    claim_text: It must send nothing in a wake that only an event caused, unless its script is trade
    role: exception
    status: missing
    span:
      start: 276
      end: 360
    subjects:
      - plugins.agent_scripted_sends
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c2f0ec3b5651562c486498d384371c0e5ccea73db0ae5e7860dcc468b8dc81c7
logic_claims:
  - CLAIM-FA5932E5F60E079B
  - CLAIM-A412C9035229C63E
  - CLAIM-59B9489CC62C5EDA
  - CLAIM-D8B21F672C67BA69
id: REQ-plugins-agent-scripted-sends
type: req
---
The scripted agent must send an intent whose answer got lost again under the same ID, at most three times in all. It must end its wake as done once an intent or a call is refused because the fief takes none. It must send the 50 intents of burst without waiting for an answer. It must send nothing in a wake that only an event caused, unless its script is trade.

## Context

An agent that answers its own denials or repeats a refused intent would bury what the criteria look at. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-48, D-233, D-240, D-256, D-263 and D-300 in docs/DESIGN.md, with the coordinator session's brief on the scripted agent, 2026-12-26.