---
title: A reset of the demo empties the schemas of the fiefs, the order gateway and the simulated broker with the dataset's own
status: open
firmness: exploratory
tags:
  - demo
  - decision:D-68
  - decision:D-161
  - decision:D-260
semantic_text: A reset of the demo empties the schemas of the fiefs, the order gateway, the simulated broker and the agents' wakes with the dataset's own; a reset creates again those of the four that the database had, and no other.
rationale: 'A fief, an order, a simulated account or a wake that outlives the ledger it was made on names holdings that are gone, and the core that runs while the demo is reset migrates only when it starts. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-18, D-68, D-161, D-233, D-260 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's findings of the reviews of the simulated broker and the wakes, 2026-12-25
  recorded_at: '2026-12-25T07:42:24.000Z'
semantic_inventory:
  - claim_key: CLAIM-9572D1DEC91BC749
    claim_text: A reset of the demo empties the schemas of the fiefs, the order gateway, the simulated broker and the agents' wakes with the dataset's own
    role: descriptive
    status: missing
    span:
      start: 0
      end: 138
    subjects:
      - demo.trading_reset
  - claim_key: CLAIM-96A39C3848CFB8DF
    claim_text: a reset creates again those of the four that the database had, and no other
    role: descriptive
    status: missing
    span:
      start: 140
      end: 215
    subjects:
      - demo.trading_reset
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 720c687ce4d886a30da8d93184cbd69f8c5f8c4876151154fefff357c035a8a1
logic_claims:
  - CLAIM-9572D1DEC91BC749
  - CLAIM-96A39C3848CFB8DF
id: REQ-demo-reset-empties-agent-trading
type: req
---
A reset of the demo empties the schemas of the fiefs, the order gateway, the simulated broker and the agents' wakes with the dataset's own; a reset creates again those of the four that the database had, and no other.

## Context

A fief, an order, a simulated account or a wake that outlives the ledger it was made on names holdings that are gone, and the core that runs while the demo is reset migrates only when it starts. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-18, D-68, D-161, D-233, D-260 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's findings of the reviews of the simulated broker and the wakes, 2026-12-25.