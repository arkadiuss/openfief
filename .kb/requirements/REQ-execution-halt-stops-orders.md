---
title: A halt keeps an order from being placed or has it cancelled
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-233
  - decision:D-245
  - decision:D-249
semantic_text: A kill, a suspension or a revoke that is stored before an attempt to place an order keeps it from being placed; one stored after has the order cancelled, and the gateway asks until the broker says that it isn't open.
rationale: A kill has to leave nothing open at the broker (D-245), also in the moment between the last look at the fief and the call.
origin:
  kind: agent
  ref: Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23
  recorded_at: '2026-12-23T21:13:22.202Z'
semantic_inventory:
  - claim_key: CLAIM-AC6857A2A75B43D9
    claim_text: A kill, a suspension or a revoke that is stored before an attempt to place an order keeps it from being placed
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 110
    subjects:
      - execution.halt_stops_orders
  - claim_key: CLAIM-74091BB4BD885C35
    claim_text: one stored after has the order cancelled, and the gateway asks until the broker says that it isn't open
    role: descriptive
    status: missing
    span:
      start: 112
      end: 215
    subjects:
      - execution.halt_stops_orders
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8e5918a34046e4c60f843704e57e73bccf802399639c4ba2d0e6b6a1120e3d12
logic_claims:
  - CLAIM-AC6857A2A75B43D9
  - CLAIM-74091BB4BD885C35
id: REQ-execution-halt-stops-orders
type: req
---
A kill, a suspension or a revoke that is stored before an attempt to place an order keeps it from being placed; one stored after has the order cancelled, and the gateway asks until the broker says that it isn't open.

## Context

A kill has to leave nothing open at the broker (D-245), also in the moment between the last look at the fief and the call.

## Source

> **[D-233]** 5. A kill at agent, sleeve and global scope sends cancellations for all working orders within 5 seconds, suspends every fief in scope and sells nothing.

Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23.