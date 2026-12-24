---
title: An intent has at most one order at the broker
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-233
  - decision:D-240
semantic_text: An attempt to place an intent's order is stored before the broker is called, by one replica only; the order of an attempt without an answer is placed again only once the broker's events and its list of orders have shown that the attempt made none; an attempt older than the broker's memory is never repeated.
rationale: 'A crash or a lost answer must neither lose an order nor double it: a doubled one would spend the lease twice (GR-6). That a broker knows no order says nothing once it may have forgotten it.'
origin:
  kind: agent
  ref: The coordinator session's brief to fix what an independent review of the order gateway found, under author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, 2026-12-23
  recorded_at: '2026-12-23T23:34:53.158Z'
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
  - claim_key: CLAIM-DC6B1257324CD6C5
    claim_text: the order of an attempt without an answer is placed again only once the broker's events and its list of orders have shown that the attempt made none
    role: descriptive
    status: missing
    span:
      start: 98
      end: 246
    subjects:
      - execution.order_placed_once
  - claim_key: CLAIM-48BE8DEA1DD7CED5
    claim_text: an attempt older than the broker's memory is never repeated
    role: descriptive
    status: missing
    span:
      start: 248
      end: 307
    subjects:
      - execution.order_placed_once
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: dff81e3762736bddabe5a8a97405ce366b9bffd04ab6d0a5a6ebd653bbb1582a
logic_claims:
  - CLAIM-7046347DB821468B
  - CLAIM-DC6B1257324CD6C5
  - CLAIM-48BE8DEA1DD7CED5
id: REQ-execution-order-placed-once
type: req
---
An attempt to place an intent's order is stored before the broker is called, by one replica only; the order of an attempt without an answer is placed again only once the broker's events and its list of orders have shown that the attempt made none; an attempt older than the broker's memory is never repeated.

## Context

A crash or a lost answer must neither lose an order nor double it: a doubled one would spend the lease twice (GR-6). That a broker knows no order says nothing once it may have forgotten it.

## Source

> **[D-240]** The gateway enforces GR-6 in layers, none of which depends on the agent.

The coordinator session's brief to fix what an independent review of the order gateway found, under author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, 2026-12-23.