---
title: Only the owner settles an order the broker says nothing more of
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-247
  - decision:D-249
semantic_text: An order the broker says nothing more of, and no longer knows, keeps its reservation until an event of it comes or the owner settles it at what is booked.
rationale: Nothing the gateway can still ask tells whether such an order was filled, so to release or to repeat it would be a guess.
origin:
  kind: agent
  ref: The coordinator session's brief to fix what an independent review of the order gateway found, under author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, 2026-12-23
  recorded_at: '2026-12-23T23:35:10.050Z'
semantic_inventory:
  - claim_key: CLAIM-F9D5DBA5169FA93F
    claim_text: An order the broker says nothing more of, and no longer knows, keeps its reservation until an event of it comes or the owner settles it at what is booked
    role: descriptive
    status: missing
    span:
      start: 0
      end: 153
    subjects:
      - execution.owner_settles_order
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2938c7a38e706148386e9876996fbf3752bcec0d3ece41303b4906c6949139af
logic_claims:
  - CLAIM-F9D5DBA5169FA93F
id: REQ-execution-owner-settles-unknown-order
type: req
---
An order the broker says nothing more of, and no longer knows, keeps its reservation until an event of it comes or the owner settles it at what is booked.

## Context

Nothing the gateway can still ask tells whether such an order was filled, so to release or to repeat it would be a guess.

## Source

> **[D-247]** The gateway compares the ledger with the broker's cash, holdings and open orders after every fill and on a schedule, and any unexplained difference suspends the affected fief.

The coordinator session's brief to fix what an independent review of the order gateway found, under author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, 2026-12-23.