---
title: An order nobody can account for hides no shortage
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-281
semantic_text: An order that may have traded units nobody booked explains missing cash only for units the account has beyond its ledger, and missing units only for cash that came in.
rationale: Such an order may stay for as long as the owner needs. If it explained any shortage, other fiefs would go on with cash or units that are gone.
origin:
  kind: agent
  ref: Coordinator session's brief to fix four findings of a review of the order gateway on accounts kept for agents (F1 to F4), under decisions D-279, D-281 and D-292, docs/DESIGN.md at f398d0ac, 2026-12-24
  recorded_at: '2026-12-24T17:07:28.105Z'
semantic_inventory:
  - claim_key: CLAIM-9ECD4F9763436C5E
    claim_text: An order that may have traded units nobody booked explains missing cash only for units the account has beyond its ledger, and missing units only for cash that came in
    role: descriptive
    status: missing
    span:
      start: 0
      end: 166
    subjects:
      - execution.unbooked-order-leeway
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b1b999be8624215d7ae3ed670ea1ff12b236fd6eb93932e16a881c284f5c3201
logic_claims:
  - CLAIM-9ECD4F9763436C5E
id: REQ-execution-unbooked-order-explains
type: req
---
An order that may have traded units nobody booked explains missing cash only for units the account has beyond its ledger, and missing units only for cash that came in.

## Context

Such an order may stay for as long as the owner needs. If it explained any shortage, other fiefs would go on with cash or units that are gone.

## Source

> **[D-281]** A buy of the gateway's whose fill hasn't arrived looks like a surplus too, so cash or units count as a direct trade's only once no order carrying the reference explains them. [...] A fief is short of cash when the account's cash in a currency no longer covers what its fiefs still have to spend in it, and short of holdings when the account holds fewer units of an instrument than its fiefs do.

Author decision D-281 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review's findings, 2026-12-24.