---
title: A sell-all's percentage is above 0 and under 100, its price exact or rounded up to a tick, and an instrument with no current quote takes a price the owner confirmed
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-266
  - decision:D-243
  - proposal:P-76
semantic_text: The percentage an order of the owner's sell-all is priced below its instrument's latest quote is above 0 and under 100, with 3 percent suggested, and the quote is from the current trading day; the price is exact, or with a tick given rounded once, up to a whole number of ticks; with no quote from the current trading day the order takes only a price the owner explicitly confirmed, as it is, and without one it is not placed.
rationale: Reason not stated beyond the decisions' own text
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:25.901Z'
semantic_inventory:
  - claim_key: CLAIM-E7F5361BCE866EB1
    claim_text: The percentage an order of the owner's sell-all is priced below its instrument's latest quote is above 0 and under 100, with 3 percent suggested, and the quote is from the current trading day
    role: descriptive
    status: missing
    span:
      start: 0
      end: 191
    subjects:
      - fiefs.sale_price
  - claim_key: CLAIM-46C263DF9F90B42A
    claim_text: the price is exact, or with a tick given rounded once, up to a whole number of ticks
    role: descriptive
    status: missing
    span:
      start: 193
      end: 277
    subjects:
      - fiefs.sale_price
  - claim_key: CLAIM-D7BB8DCF966C82A8
    claim_text: with no quote from the current trading day the order takes only a price the owner explicitly confirmed, as it is, and without one it is not placed
    role: descriptive
    status: missing
    span:
      start: 279
      end: 425
    subjects:
      - fiefs.sale_price
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6fc5f0a1dd70d72ae2adaa33e3b720bac793e1161a52ff430665bf303889bafd
logic_claims:
  - CLAIM-E7F5361BCE866EB1
  - CLAIM-46C263DF9F90B42A
  - CLAIM-D7BB8DCF966C82A8
id: REQ-fiefs-sale-price
type: req
---
The percentage an order of the owner's sell-all is priced below its instrument's latest quote is above 0 and under 100, with 3 percent suggested, and the quote is from the current trading day; the price is exact, or with a tick given rounded once, up to a whole number of ticks; with no quote from the current trading day the order takes only a price the owner explicitly confirmed, as it is, and without one it is not placed.

## Context

Reason not stated beyond the texts quoted below.

## Source

> The sale the owner confirms from a kill or a drawdown item (D-245, D-246) places limit orders, each priced a percentage below the instrument's latest quote (D-243): 3% unless the owner changes it in the dialog. It fills at once in an ordinary market and never sells at any price. What is unfilled at the close returns as an attention item to price again.
>
> A price band compares an intent's limit price with the latest quote from the owner's own market-data connector (D-22), delayed where that is what the connector serves.
>
> The owner's own sale. The sale of D-245 and D-266 is the owner's action, not an agent's intent, so the fief's mode doesn't limit it. On an account with a trading connection the orders are routed once the owner confirms with a passkey check; on an account without one they follow the manual path, shown for the owner to place by hand and matched on import (P-70). A holding with no price doesn't hold back the rest: the others are sold, and that one is shown for the owner to price.

D-266, D-243, P-76, docs/DESIGN.md and docs/proposals/control-plane.md.