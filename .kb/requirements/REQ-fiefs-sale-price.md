---
title: Each order of a sell-all is limited a percentage below its instrument's latest quote, or at a price the owner confirmed for want of one
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-266
  - decision:D-243
  - proposal:P-76
semantic_text: Each order of the owner's sell-all is a limit order priced a percentage, above 0 and under 100, below its instrument's latest quote from the current trading day, with 3 percent suggested; the price is exact, or with a tick given rounded once, up to a whole number of ticks; with no quote from the current trading day the order takes only a price the owner explicitly confirmed, as it is, and without one it is not placed.
rationale: Reason not stated beyond the decisions' own text
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:25.901Z'
semantic_inventory:
  - claim_key: CLAIM-465A305580F9D78D
    claim_text: Each order of the owner's sell-all is a limit order priced a percentage, above 0 and under 100, below its instrument's latest quote from the current trading day, with 3 percent suggested
    role: descriptive
    status: missing
    span:
      start: 0
      end: 186
    subjects:
      - fiefs.sale_price
  - claim_key: CLAIM-46C263DF9F90B42A
    claim_text: the price is exact, or with a tick given rounded once, up to a whole number of ticks
    role: descriptive
    status: missing
    span:
      start: 188
      end: 272
    subjects:
      - fiefs.sale_price
  - claim_key: CLAIM-D7BB8DCF966C82A8
    claim_text: with no quote from the current trading day the order takes only a price the owner explicitly confirmed, as it is, and without one it is not placed
    role: descriptive
    status: missing
    span:
      start: 274
      end: 420
    subjects:
      - fiefs.sale_price
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: efc5ac80a87e905e4fe36c3f859d0bfb5dee43abaf9a2a11b4f716ca9f8e48d6
logic_claims:
  - CLAIM-465A305580F9D78D
  - CLAIM-46C263DF9F90B42A
  - CLAIM-D7BB8DCF966C82A8
id: REQ-fiefs-sale-price
type: req
---
Each order of the owner's sell-all is a limit order priced a percentage, above 0 and under 100, below its instrument's latest quote from the current trading day, with 3 percent suggested; the price is exact, or with a tick given rounded once, up to a whole number of ticks; with no quote from the current trading day the order takes only a price the owner explicitly confirmed, as it is, and without one it is not placed.

## Context

Reason not stated beyond the texts quoted below.

## Source

> The sale the owner confirms from a kill or a drawdown item (D-245, D-246) places limit orders, each priced a percentage below the instrument's latest quote (D-243): 3% unless the owner changes it in the dialog. It fills at once in an ordinary market and never sells at any price. What is unfilled at the close returns as an attention item to price again.
>
> A price band compares an intent's limit price with the latest quote from the owner's own market-data connector (D-22), delayed where that is what the connector serves.
>
> The owner's own sale. The sale of D-245 and D-266 is the owner's action, not an agent's intent, so the fief's mode doesn't limit it. On an account with a trading connection the orders are routed once the owner confirms with a passkey check; on an account without one they follow the manual path, shown for the owner to place by hand and matched on import (P-70). A holding with no price doesn't hold back the rest: the others are sold, and that one is shown for the owner to price.

D-266, D-243, P-76, docs/DESIGN.md and docs/proposals/control-plane.md.