---
title: A sell-all's percentage is above 0 and under 100, its price exact or rounded up to a tick, and an instrument with no current quote takes a price the owner confirmed
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-266
  - decision:D-243
  - decision:D-271
  - decision:D-278
semantic_text: The percentage an order of the owner's sell-all is priced below its instrument's latest quote is above 0 and under 100, with 3 percent suggested, and the quote is the latest price the connector has, the last close included, up to five trading days old; the price is exact, or with a tick given rounded once, up to a whole number of ticks; with no such quote the order takes only a price the owner explicitly confirmed, as it is, and without one it is not placed.
rationale: Reason not stated beyond the decisions' own text
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:25.901Z'
semantic_inventory:
  - claim_key: CLAIM-1A65208C84CFF9A9
    claim_text: The percentage an order of the owner's sell-all is priced below its instrument's latest quote is above 0 and under 100, with 3 percent suggested, and the quote is the latest price the connector has, the last close included, up to five trading days old
    role: descriptive
    status: missing
    span:
      start: 0
      end: 251
    subjects:
      - fiefs.sale_price
  - claim_key: CLAIM-46C263DF9F90B42A
    claim_text: the price is exact, or with a tick given rounded once, up to a whole number of ticks
    role: descriptive
    status: missing
    span:
      start: 253
      end: 337
    subjects:
      - fiefs.sale_price
  - claim_key: CLAIM-6F5E123AD3808D7E
    claim_text: with no such quote the order takes only a price the owner explicitly confirmed, as it is, and without one it is not placed
    role: descriptive
    status: missing
    span:
      start: 339
      end: 461
    subjects:
      - fiefs.sale_price
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5a9e71a75bbb211c96fed8d96c90ffca4131abf77a405bfebe15874e7fb0a37c
logic_claims:
  - CLAIM-1A65208C84CFF9A9
  - CLAIM-46C263DF9F90B42A
  - CLAIM-6F5E123AD3808D7E
id: REQ-fiefs-sale-price
type: req
---
The percentage an order of the owner's sell-all is priced below its instrument's latest quote is above 0 and under 100, with 3 percent suggested, and the quote is the latest price the connector has, the last close included, up to five trading days old; the price is exact, or with a tick given rounded once, up to a whole number of ticks; with no such quote the order takes only a price the owner explicitly confirmed, as it is, and without one it is not placed.

## Context

Reason not stated beyond the texts quoted below.

## Source

> The sale the owner confirms from a kill or a drawdown item (D-245, D-246) places limit orders, each priced a percentage below the instrument's latest quote (D-243): 3% unless the owner changes it in the dialog. It fills at once in an ordinary market and never sells at any price. What is unfilled at the close returns as an attention item to price again.
>
> A price band compares an intent's limit price with the latest quote from the owner's own market-data connector (D-22), delayed where that is what the connector serves.
>
> That sale is the owner's own action, not an agent's intent, so the fief's mode doesn't limit it. The owner confirms it with a passkey check. On an account with a trading connection its orders are then routed; on an account without one they are shown for the owner to place by hand and matched when the import arrives. A holding with no price doesn't hold back the rest: the others are sold, and that one is shown for the owner to price.
>
> The latest quote of D-243 is the latest price the connector has. Outside a session, and before a session's first trade, that is the last close (D-21). During a session, where the connector has no quote from that session for an instrument, the band is measured from the last close too. Each policy decision says which price it used and how old it was. A price more than five trading days old is no quote: an intent an agent sends is rejected (D-248), and an approval isn't taken until there is one (D-277). The owner's sale (D-266) prices from the same quote.

D-266, D-243, D-271, D-278, docs/DESIGN.md.