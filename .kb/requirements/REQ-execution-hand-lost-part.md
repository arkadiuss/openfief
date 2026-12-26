---
title: No true answer books an order's units twice
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-291
semantic_text: Where the import has lost a booked part of an order, a transaction is asked about as that part, as what is left of the order, or as both in one, and a yes to any of them books no units that are booked already.
rationale: A bank can rename its transactions or merge them. Each question then has one true answer, and answering all of them truthfully must leave the fief with what the owner bought.
origin:
  kind: agent
  ref: D-291 of docs/DESIGN.md as of 2026-12-26, and the coordinator session's review of that day of the parts of an order placed by hand
  recorded_at: '2026-12-26T18:13:46.891Z'
semantic_inventory:
  - claim_key: CLAIM-801A64690303B62E
    claim_text: Where the import has lost a booked part of an order, a transaction is asked about as that part, as what is left of the order, or as both in one, and a yes to any of them books no units that are booked already
    role: descriptive
    status: missing
    span:
      start: 0
      end: 208
    subjects:
      - execution.hand_lost_part
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f235b5140fd256353ae6a36dad78e7b4de808413b0353cd6f71d3be6c9120069
logic_claims:
  - CLAIM-801A64690303B62E
id: REQ-execution-hand-lost-part
type: req
---
Where the import has lost a booked part of an order, a transaction is asked about as that part, as what is left of the order, or as both in one, and a yes to any of them books no units that are booked already.

## Context

A bank can rename its transactions or merge them. Each question then has one true answer, and answering all of them truthfully must leave the fief with what the owner bought.

## Source

> A transaction that fits a waiting intent's account, instrument and side in any other way, such as a part of its quantity or one that arrives before the owner has marked the intent, is held, and an attention item (D-130) asks the owner whether it is that intent's.

docs/DESIGN.md, D-291, with the coordinator session's review of 2026-12-26.