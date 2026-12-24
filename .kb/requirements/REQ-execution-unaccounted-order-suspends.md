---
title: An order nobody can account for suspends its fief
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-292
semantic_text: Once nobody can say what became of an order, since the broker never answered and may have forgotten it, the gateway marks the order and suspends its fief in one step, and never places the order again.
rationale: D-292 asks for it. Done in one step, no other order of the fief goes out while its books may lack a fill.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T13:39:34.049Z'
semantic_inventory:
  - claim_key: CLAIM-FBB2E10C7234F281
    claim_text: Once nobody can say what became of an order, since the broker never answered and may have forgotten it, the gateway marks the order and suspends its fief in one step, and never places the order again
    role: descriptive
    status: missing
    span:
      start: 0
      end: 199
    subjects:
      - execution.unaccounted-order
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 9cc3c408c95e2ea529dbb355c7493754059a370174e34512116c52ae84b7aa8a
logic_claims:
  - CLAIM-FBB2E10C7234F281
id: REQ-execution-unaccounted-order-suspends
type: req
---
Once nobody can say what became of an order, since the broker never answered and may have forgotten it, the gateway marks the order and suspends its fief in one step, and never places the order again.

## Context

D-292 asks for it. Done in one step, no other order of the fief goes out while its books may lack a fill.

## Source

> **[D-292]** If the gateway can't ask about the order within that time, and the broker's open orders don't show it, nobody can say whether the order was never taken or was taken, finished and forgotten. The gateway never places it again. It keeps the reservation, marks the order unaccounted for and suspends the fief.

Author decisions D-279, D-280 and D-292 in section 4 of docs/DESIGN.md, with the coordinator session's brief for accounts kept for agents, 2026-12-24.