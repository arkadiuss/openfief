---
title: Following proposal P-27, pending the author's decision, the simulated broker trades limit orders deterministically and books manual trades
status: open
firmness: default
semantic_text: Following proposal P-27, pending the author's decision, the simulated broker accepts only limit orders for instruments it trades that its free cash or free units cover, rejects the rest and any order a test scripted to reject, fills an order only at a scripted price that reaches its limit and never past its quantity, releases what a cancelled order held, and books manual trades with no order, opening no connection and reading no clock.
tags:
  - control-plane
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:12:16.784Z'
semantic_inventory:
  - claim_key: CLAIM-23DA5A8D2867DA7B
    claim_text: Following proposal P-27, pending the author's decision, the simulated broker accepts only limit orders for instruments it trades that its free cash or free units cover, rejects the rest and any order a test scripted to reject, fills an order only at a scripted price that reaches its limit and never past its quantity, releases what a cancelled order held, and books manual trades with no order, opening no connection and reading no clock
    role: descriptive
    status: missing
    span:
      start: 0
      end: 438
    subjects:
      - execution.simulated_broker
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: bd23ff55547b368b11c3e1824a198a7ff66a1ae67b6b2ac452018ff26b716098
logic_claims:
  - CLAIM-23DA5A8D2867DA7B
id: REQ-execution-simulated-broker
type: req
---
Following proposal P-27, pending the author's decision, the simulated broker accepts only limit orders for instruments it trades that its free cash or free units cover, rejects the rest and any order a test scripted to reject, fills an order only at a scripted price that reaches its limit and never past its quantity, releases what a cancelled order held, and books manual trades with no order, opening no connection and reading no clock.

## Context

The coordinator session asked for pure domain code for M1's offensive agents, on a branch that does not merge until the author answers the design questions. The behaviour follows a proposal in docs/proposals/control-plane.md, which is not a decision: this requirement is default strength, records no approval, and stands only until the author decides that proposal, when it is confirmed, changed or closed. Reason not stated beyond the proposal's own text.

## Source

> A deterministic in-process simulated broker, following the xtbtest/cosigntest pattern. Synthetic made-up instruments and scripted prices. Limit orders only, with accept, reject, partial and final fills, cancel, cash and holdings. A "manual trade" injector, for later reconciliation tests (P-27.6). No network.

Coordinator brief, 2026-12-22.