---
title: The trading is handed what it trades over
status: open
firmness: exploratory
tags:
  - control-plane
semantic_text: newTrading of cmd/core takes the broker, its accounts, its market data, the closes and the venue's calendar from its caller; a demo's core hands it the simulated ones.
rationale: 'A real broker brings its own of each, so the function that joins the trading''s parts builds none of them. Exploratory: it records how the implementation reads the decision, for the author to confirm or change.'
origin:
  kind: agent
  ref: 'docs/dev/code-organization.md, "The composition root": the author''s decision on what cmd/core holds'
  recorded_at: '2027-01-01T20:18:13.000Z'
semantic_inventory:
  - claim_key: CLAIM-6310041B44522584
    claim_text: newTrading of cmd/core takes the broker, its accounts, its market data, the closes and the venue's calendar from its caller
    role: descriptive
    status: missing
    span:
      start: 0
      end: 123
    subjects:
      - core.trading.handed
  - claim_key: CLAIM-FC274452180E7B75
    claim_text: a demo's core hands it the simulated ones
    role: descriptive
    status: missing
    span:
      start: 125
      end: 166
    subjects:
      - core.trading.handed
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 85cdd476d1cf97eba4be27637c57a2e5e6b192ff8eae462b1bdf8c5498e5f210
logic_claims:
  - CLAIM-6310041B44522584
  - CLAIM-FC274452180E7B75
id: REQ-core-trading-handed
type: req
---
newTrading of cmd/core takes the broker, its accounts, its market data, the closes and the venue's calendar from its caller; a demo's core hands it the simulated ones.

## Context

A real broker brings its own of each, so the function that joins the trading's parts builds none of them. Exploratory: it records how the implementation reads the decision, for the author to confirm or change.

## Source

docs/dev/code-organization.md, "The composition root": the author's decision on what cmd/core holds.