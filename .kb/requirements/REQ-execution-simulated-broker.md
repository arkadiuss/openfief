---
title: The simulated broker trades limit orders deterministically and books manual trades
status: open
firmness: exploratory
semantic_text: The simulated broker accepts only limit orders for instruments it trades that its free cash or free units cover, rejects the rest and any order a test scripted to reject, fills an order only at a scripted price that reaches its limit and never past its quantity, releases what a cancelled order held, and books manual trades with no order, opening no connection and reading no clock.
tags:
  - control-plane
  - decision:D-233
origin:
  kind: agent
  ref: Proposal P-27 of docs/proposals/control-plane.md, pending the author's decision; design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25, 2026-12-23
  recorded_at: '2026-12-23T01:36:45.007Z'
semantic_inventory:
  - claim_key: CLAIM-48EB32DF5BCF9058
    claim_text: The simulated broker accepts only limit orders for instruments it trades that its free cash or free units cover, rejects the rest and any order a test scripted to reject, fills an order only at a scripted price that reaches its limit and never past its quantity, releases what a cancelled order held, and books manual trades with no order, opening no connection and reading no clock
    role: descriptive
    status: missing
    span:
      start: 0
      end: 382
    subjects:
      - execution.simulated_broker
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d87f0033fc60a79d1778050bdd3ea5332866b141f97a3b1bde70f54a23e2a18c
logic_claims:
  - CLAIM-48EB32DF5BCF9058
id: REQ-execution-simulated-broker
type: req
---
The simulated broker accepts only limit orders for instruments it trades that its free cash or free units cover, rejects the rest and any order a test scripted to reject, fills an order only at a scripted price that reaches its limit and never past its quantity, releases what a cancelled order held, and books manual trades with no order, opening no connection and reading no clock.

## Context

The behaviour follows proposal P-27 of docs/proposals/control-plane.md, which is not a decision; the design session answered the implementer's questions on it and is updating it. This requirement is exploratory, records no approval, and stands only until the author decides it, when it is confirmed, changed or closed. Reason not stated beyond the proposal's own text.

## Source

> A deterministic in-process simulated broker (P-27) with made-up instruments, scripted prices, limit orders only, partial and final fills, cancel and a manual-trade injector.

Design session answers to the implementer's questions on proposals P-12, P-13, P-24 and P-25, 2026-12-23.