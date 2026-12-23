---
title: An intent has at most one order at the broker
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-233
  - decision:D-240
semantic_text: An attempt to place an intent's order is stored before the broker is called, by one replica only; one without an answer is looked up at the broker by its client reference before the order is placed again.
rationale: 'A crash or a lost answer must neither lose an order nor double it: a doubled one would spend the lease twice (GR-6).'
origin:
  kind: agent
  ref: Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23
  recorded_at: '2026-12-23T21:13:17.224Z'
semantic_inventory:
  - claim_key: CLAIM-7046347DB821468B
    claim_text: An attempt to place an intent's order is stored before the broker is called, by one replica only
    role: definition
    status: ontology_gap
    span:
      start: 0
      end: 96
    subjects:
      - execution.order_placed_once
  - claim_key: CLAIM-6758E1CBB2BEDEA2
    claim_text: one without an answer is looked up at the broker by its client reference before the order is placed again
    role: normative
    status: ontology_gap
    span:
      start: 98
      end: 203
    subjects:
      - execution.order_placed_once
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7ca7dfb18689f50609422362d2e61516f81bcc3dfec3cf7197d31a984b7a86a9
logic_claims:
  - CLAIM-7046347DB821468B
  - CLAIM-6758E1CBB2BEDEA2
id: REQ-execution-order-placed-once
type: req
---
An attempt to place an intent's order is stored before the broker is called, by one replica only; one without an answer is looked up at the broker by its client reference before the order is placed again.

## Context

A crash or a lost answer must neither lose an order nor double it: a doubled one would spend the lease twice (GR-6).

## Source

> **[D-240]** The gateway enforces GR-6 in layers, none of which depends on the agent.

Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23.