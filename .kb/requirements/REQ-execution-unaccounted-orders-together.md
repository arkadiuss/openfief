---
title: Unaccounted orders of one instrument on one account are settled in one step
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-292
semantic_text: The owner settles the orders of one instrument on one account that nobody can account for all in one step, or none of them is settled.
rationale: A buy and a sale could each hide the other's fill in the account's units, so one of them alone proves nothing.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T13:39:36.493Z'
semantic_inventory:
  - claim_key: CLAIM-7418FEC9365528AE
    claim_text: The owner settles the orders of one instrument on one account that nobody can account for all in one step, or none of them is settled
    role: descriptive
    status: missing
    span:
      start: 0
      end: 133
    subjects:
      - execution.settled-together
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: db13bf5194fd5b46c2382c2c6ec131dd788a13166f003972df152c9cc0fa86e5
logic_claims:
  - CLAIM-7418FEC9365528AE
id: REQ-execution-unaccounted-orders-together
type: req
---
The owner settles the orders of one instrument on one account that nobody can account for all in one step, or none of them is settled.

## Context

A buy and a sale could each hide the other's fill in the account's units, so one of them alone proves nothing.

## Source

> **[D-292]** Unaccounted orders for the same instrument on one account are settled together in one step, since a buy and a sale could each hide the other's fill. Settling is refused while any of them may still be open, and unless, with all of them taken as unfilled, the account's units of that instrument and its cash in that currency match the ledger (D-280)

Author decisions D-279, D-280 and D-292 in section 4 of docs/DESIGN.md, with the coordinator session's brief for accounts kept for agents, 2026-12-24.