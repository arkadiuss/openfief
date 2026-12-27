---
title: An order whose intent has expired is cancelled
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-306
semantic_text: When the expiry of an intent passes, its order that is routed or working at the broker is cancelled.
rationale: An order an agent meant for one session would otherwise fill in a later one, at a price nobody looked at again.
origin:
  kind: agent
  ref: D-306 of docs/DESIGN.md as of 2026-12-26 and the coordinator session's brief of that day
  recorded_at: '2026-12-26T21:57:45.917Z'
semantic_inventory:
  - claim_key: CLAIM-8DDC28E8BBDA4B21
    claim_text: When the expiry of an intent passes, its order that is routed or working at the broker is cancelled
    role: condition
    status: ontology_gap
    span:
      start: 0
      end: 99
    subjects:
      - execution.order_end
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: eb3242966a5af54ece13340462010d9249b1faca42d9a2973388129a4298108b
logic_claims:
  - CLAIM-8DDC28E8BBDA4B21
id: REQ-execution-order-expires
type: req
---
When the expiry of an intent passes, its order that is routed or working at the broker is cancelled.

## Context

An order an agent meant for one session would otherwise fill in a later one, at a price nobody looked at again.

## Source

> Expiry ends an intent as D-249 has it: before routing its reservation is released, and a routed or working order is cancelled.

docs/DESIGN.md, D-306.