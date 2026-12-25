---
title: The attention items of agent trading are listed and counted in the owner's own session alone, and name no amount
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-132
semantic_text: The attention items of agent trading are listed and counted in the owner's own session alone; their details name no amount, price or number of units.
rationale: No decision shows a household member what agents do, and the details go into the outbox that notifications are sent from.
origin:
  kind: agent
  ref: Author decisions D-130, D-196, D-239, D-247, D-275, D-279, D-281, D-286, D-292 and D-294 in section 4 of docs/DESIGN.md, with the coordinator session's brief for the attention items of agent trading, 2026-12-24
  recorded_at: '2026-12-24T19:31:23.240Z'
semantic_inventory:
  - claim_key: CLAIM-AFE7C50047FD841D
    claim_text: The attention items of agent trading are listed and counted in the owner's own session alone
    role: descriptive
    status: missing
    span:
      start: 0
      end: 92
    subjects:
      - attention.agent_trading_viewers
  - claim_key: CLAIM-E52939C568F37F7A
    claim_text: their details name no amount, price or number of units
    role: descriptive
    status: missing
    span:
      start: 94
      end: 148
    subjects:
      - attention.agent_trading_viewers
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 47f1e5fd089f6405ef35f631f65991a9f7cb4eb9d470674709c863e37d96e4ca
logic_claims:
  - CLAIM-AFE7C50047FD841D
  - CLAIM-E52939C568F37F7A
id: REQ-attention-agent-trading-owner-only
type: req
---
The attention items of agent trading are listed and counted in the owner's own session alone; their details name no amount, price or number of units.

## Context

No decision shows a household member what agents do, and the details go into the outbox that notifications are sent from.

## Source

Author decisions D-130, D-196, D-239, D-247, D-275, D-279, D-281, D-286, D-292 and D-294 in section 4 of docs/DESIGN.md, with the coordinator session's brief for the attention items of agent trading, 2026-12-24.