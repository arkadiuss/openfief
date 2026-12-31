---
title: The demo's agent goes on trading after its history
status: open
firmness: exploratory
tags:
  - demo
  - agents
  - decision:D-300
semantic_text: After its played history, and with no act of an owner, the demo's agent must send an order at least every six trading days, and its fief must not reach its drawdown limit within two years of the made-up prices.
rationale: 'A demo whose agent sends nothing for weeks, or waits suspended for an owner it doesn''t have, doesn''t show what D-300 is for. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decision D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief that the demo's agent keeps trading after its played history, 2026-12-31
  recorded_at: '2026-12-31T23:03:31.000Z'
semantic_inventory:
  - claim_key: CLAIM-ED7045402913926A
    claim_text: After its played history, and with no act of an owner, the demo's agent must send an order at least every six trading days, and its fief must not reach its drawdown limit within two years of the made-up prices
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 209
    subjects:
      - demo.agent_after_history
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7c35f9d0b800c8aa3cc236adce1c5847f390c6ce26a91af5a48f6c9fb9bdf982
logic_claims:
  - CLAIM-ED7045402913926A
id: REQ-demo-agent-goes-on
type: req
---
After its played history, and with no act of an owner, the demo's agent must send an order at least every six trading days, and its fief must not reach its drawdown limit within two years of the made-up prices.

## Context

A demo whose agent sends nothing for weeks, or waits suspended for an owner it doesn't have, doesn't show what D-300 is for. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decision D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief that the demo's agent keeps trading after its played history, 2026-12-31.