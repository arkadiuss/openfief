---
title: An agent can withdraw its intent at any point before it is filled
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-249
semantic_text: 'The agent that sent an intent can withdraw it at any point before it is filled: a reserved or waiting one is released, a routed one whose order the broker never took is released, and an order at the broker is cancelled; while a call to the broker is unanswered nothing is released. An agent can''t withdraw the owner''s own sale.'
rationale: An agent that changes its mind shouldn't have to wait for its order to be accepted, and money released while an order may still be open could be spent twice.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, by which a kill spares the owner's open sales, and an agent withdraws its intent before a fill, after decisions D-245, D-249 and D-271, docs/DESIGN.md at 1cd2d440, 2026-12-24
  recorded_at: '2026-12-24T07:13:20.821Z'
semantic_inventory:
  - claim_key: CLAIM-4AFD194E0451312D
    claim_text: 'The agent that sent an intent can withdraw it at any point before it is filled: a reserved or waiting one is released, a routed one whose order the broker never took is released, and an order at the broker is cancelled'
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 218
    subjects:
      - execution.agent_withdraws
  - claim_key: CLAIM-97006DBAF8C2A73E
    claim_text: while a call to the broker is unanswered nothing is released
    role: descriptive
    status: missing
    span:
      start: 220
      end: 280
    subjects:
      - execution.agent_withdraws
  - claim_key: CLAIM-080ACF177E9D9533
    claim_text: An agent can't withdraw the owner's own sale
    role: normative
    status: missing
    span:
      start: 282
      end: 326
    subjects:
      - execution.agent_withdraws
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6e16475b5e62771503b33ebd717c7a62f6f91f26c9c297a3d48559480c3531a6
logic_claims:
  - CLAIM-4AFD194E0451312D
  - CLAIM-97006DBAF8C2A73E
  - CLAIM-080ACF177E9D9533
id: REQ-execution-agent-withdraws-before-fill
type: req
---
The agent that sent an intent can withdraw it at any point before it is filled: a reserved or waiting one is released, a routed one whose order the broker never took is released, and an order at the broker is cancelled; while a call to the broker is unanswered nothing is released. An agent can't withdraw the owner's own sale.

## Context

An agent that changes its mind shouldn't have to wait for its order to be accepted, and money released while an order may still be open could be spent twice.

## Source

> **[D-249]** A cancellation releases only what the broker confirms unfilled.

Coordinator session's brief for the order gateway, by which a kill spares the owner's open sales, and an agent withdraws its intent before a fill, after decisions D-245, D-249 and D-271, docs/DESIGN.md at 1cd2d440, 2026-12-24.