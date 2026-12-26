---
title: Unreadable fiefs cost no holding its price
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: When the core can't read what fiefs may trade, a sync must still ask the market-data connector for what the owner holds and targets, and the core must log that without naming an instrument.
origin:
  kind: agent
  ref: Coordinator session's review of the fiefs' prices, findings P-1, P-2 and P-7, 2026-12-25
  recorded_at: '2026-12-25T21:10:51.706Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 465a965cd142b4b58c0e7d15950eb098e22ad7ec1267e9dea581a4407636b97e
semantic_inventory:
  - claim_key: CLAIM-70A44DC95B650E83
    claim_text: When the core can't read what fiefs may trade, a sync must still ask the market-data connector for what the owner holds and targets, and the core must log that without naming an instrument
    role: condition
    status: missing
    span:
      start: 0
      end: 188
    subjects:
      - ingest.unreadable_fief_scope
logic_claims:
  - CLAIM-70A44DC95B650E83
id: REQ-ingest-unreadable-fief-scope
type: req
---
When the core can't read what fiefs may trade, a sync must still ask the market-data connector for what the owner holds and targets, and the core must log that without naming an instrument.

## Context

D-93 puts holdings and model targets first. This requirement is exploratory, for the author to confirm or change.

## Source

Coordinator session's review of the fiefs' prices, findings P-1, P-2 and P-7, 2026-12-25