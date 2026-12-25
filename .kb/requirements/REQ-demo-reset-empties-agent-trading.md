---
title: A reset of the demo empties the schemas of the fiefs, the order gateway and the simulated broker with the dataset's own
status: open
firmness: exploratory
tags:
  - demo
  - decision:D-68
  - decision:D-161
semantic_text: A reset of the demo empties the schemas of the fiefs, the order gateway and the simulated broker with the dataset's own; a reset creates again those of the three that the database had, and no other.
rationale: A fief, an order or a simulated account that outlives the ledger it was made on names holdings that are gone, and the core that runs while the demo is reset migrates only when it starts.
origin:
  kind: agent
  ref: Author decisions D-18, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the product's simulated broker, 2026-12-25
  recorded_at: '2026-12-25T00:58:42.852Z'
semantic_inventory:
  - claim_key: CLAIM-83F98299712718D8
    claim_text: A reset of the demo empties the schemas of the fiefs, the order gateway and the simulated broker with the dataset's own
    role: descriptive
    status: missing
    span:
      start: 0
      end: 119
    subjects:
      - demo.trading_reset
  - claim_key: CLAIM-092F5D96E6C10779
    claim_text: a reset creates again those of the three that the database had, and no other
    role: descriptive
    status: missing
    span:
      start: 121
      end: 197
    subjects:
      - demo.trading_reset
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 95287b37c892dfa4e1f79f86d40535cb8c014ab88cb9d3d2945b78e98cf8206e
logic_claims:
  - CLAIM-83F98299712718D8
  - CLAIM-092F5D96E6C10779
id: REQ-demo-reset-empties-agent-trading
type: req
---
A reset of the demo empties the schemas of the fiefs, the order gateway and the simulated broker with the dataset's own; a reset creates again those of the three that the database had, and no other.

## Context

A fief, an order or a simulated account that outlives the ledger it was made on names holdings that are gone, and the core that runs while the demo is reset migrates only when it starts. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-18, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the product's simulated broker, 2026-12-25.