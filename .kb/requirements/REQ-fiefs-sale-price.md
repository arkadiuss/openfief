---
title: Each order of a sell-all is limited a percentage below its instrument's latest quote, or at a price the owner confirmed for want of one
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-266
  - decision:D-243
semantic_text: Each order of the owner's sell-all is a limit order priced a percentage, above 0 and under 100, below its instrument's latest quote from the current trading day, with 3 percent suggested; the price is exact, or with a tick given rounded once, up to a whole number of ticks; with no quote from the current trading day the order takes only a price the owner explicitly confirmed, as it is, and without one the sell-all is refused.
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
  - claim_key: CLAIM-048450022814A137
    claim_text: with no quote from the current trading day the order takes only a price the owner explicitly confirmed, as it is, and without one the sell-all is refused
    role: descriptive
    status: missing
    span:
      start: 274
      end: 427
    subjects:
      - fiefs.sale_price
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 0f0877a4246f1aa3665f262d5bd078e2fd26d28adc5b310a723c49691fd5c769
logic_claims:
  - CLAIM-465A305580F9D78D
  - CLAIM-46C263DF9F90B42A
  - CLAIM-048450022814A137
id: REQ-fiefs-sale-price
type: req
---
Each order of the owner's sell-all is a limit order priced a percentage, above 0 and under 100, below its instrument's latest quote from the current trading day, with 3 percent suggested; the price is exact, or with a tick given rounded once, up to a whole number of ticks; with no quote from the current trading day the order takes only a price the owner explicitly confirmed, as it is, and without one the sell-all is refused.

## Context

Reason not stated beyond the decisions' own text

## Source

> The sale the owner confirms from a kill or a drawdown item (D-245, D-246) places limit orders, each priced a percentage below the instrument's latest quote (D-243): 3% unless the owner changes it in the dialog. It fills at once in an ordinary market and never sells at any price. What is unfilled at the close returns as an attention item to price again.

D-266, D-243, docs/DESIGN.md and docs/proposals/control-plane.md.