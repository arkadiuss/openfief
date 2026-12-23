---
title: A kill sells nothing; the owner's separately confirmed sell-all reserves a complete exit of each holding of a suspended or revoked fief
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
  - decision:D-246
  - decision:D-241
  - decision:D-266
  - proposal:P-76
semantic_text: A kill sells nothing; the owner's sell-all, confirmed on its own with a passkey approval, applies only to a suspended fief or a revoked one whose holdings are not handed over, and reserves a complete exit of each holding's units not already reserved for a sale, from the exit-fee reserve the holding keeps, never refused for its fee and never started by anything else; it is the owner's action, so the fief's mode does not apply, and its sale intents, allowed by the owner's sell-all naming its reservation, are routed on an account with a trading connection and await the owner to place them by hand on one without; what its orders left unsold is reported for the owner to price again.
semantic_inventory:
  - claim_key: CLAIM-A8544C8A2D981FC5
    claim_text: A kill sells nothing
    role: descriptive
    status: missing
    span:
      start: 0
      end: 20
    subjects:
      - fiefs.sell_all
  - claim_key: CLAIM-645A4C012416A08C
    claim_text: the owner's sell-all, confirmed on its own with a passkey approval, applies only to a suspended fief or a revoked one whose holdings are not handed over, and reserves a complete exit of each holding's units not already reserved for a sale, from the exit-fee reserve the holding keeps, never refused for its fee and never started by anything else
    role: descriptive
    status: missing
    span:
      start: 22
      end: 367
    subjects:
      - fiefs.sell_all
  - claim_key: CLAIM-D1936DDA33E71137
    claim_text: it is the owner's action, so the fief's mode does not apply, and its sale intents, allowed by the owner's sell-all naming its reservation, are routed on an account with a trading connection and await the owner to place them by hand on one without
    role: descriptive
    status: missing
    span:
      start: 369
      end: 615
    subjects:
      - fiefs.sell_all
  - claim_key: CLAIM-838563AC2CF63A28
    claim_text: what its orders left unsold is reported for the owner to price again
    role: descriptive
    status: missing
    span:
      start: 617
      end: 685
    subjects:
      - fiefs.sell_all
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 11d250b2a8a3c3bd00b47c2a56a580731196d8fd58655c84a8d5d4592b92630f
logic_claims:
  - CLAIM-A8544C8A2D981FC5
  - CLAIM-645A4C012416A08C
  - CLAIM-D1936DDA33E71137
  - CLAIM-838563AC2CF63A28
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:36.340Z'
rationale: Reason not stated beyond the decisions' own text
id: REQ-fiefs-sell-all
type: req
---
A kill sells nothing; the owner's sell-all, confirmed on its own with a passkey approval, applies only to a suspended fief or a revoked one whose holdings are not handed over, and reserves a complete exit of each holding's units not already reserved for a sale, from the exit-fee reserve the holding keeps, never refused for its fee and never started by anything else; it is the owner's action, so the fief's mode does not apply, and its sale intents, allowed by the owner's sell-all naming its reservation, are routed on an account with a trading connection and await the owner to place them by hand on one without; what its orders left unsold is reported for the owner to price again.

## Context

Reason not stated beyond the decisions' own text

## Source

> A kill, at agent, sleeve or global scope, cancels working orders and suspends every fief in its scope. It sells nothing. The kill dialog also offers selling everything those fiefs hold, as a second action the owner confirms separately.
>
> The owner's own sale. The sale of D-245 and D-266 is the owner's action, not an agent's intent, so the fief's mode doesn't limit it. On an account with a trading connection the orders are routed once the owner confirms with a passkey check; on an account without one they follow the manual path, shown for the owner to place by hand and matched on import (P-70).
>
> The sale the owner confirms from a kill or a drawdown item (D-245, D-246) places limit orders, each priced a percentage below the instrument's latest quote (D-243): 3% unless the owner changes it in the dialog. It fills at once in an ordinary market and never sells at any price. What is unfilled at the close returns as an attention item to price again.

D-245, D-246, D-241, D-266, P-76, docs/DESIGN.md and docs/proposals/control-plane.md.