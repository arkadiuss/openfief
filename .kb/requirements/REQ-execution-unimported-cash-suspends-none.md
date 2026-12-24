---
title: Cash that the ledger lacks suspends no fief
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-281
semantic_text: A fief isn't suspended for being short by the ledger while the broker's figures cover what the account's fiefs need, whatever was booked lately and may be missing from them.
rationale: A deposit may be at the broker before it is imported, or be imported with a new lease between two readings of one comparison. A false suspension costs the owner a signature.
origin:
  kind: agent
  ref: Coordinator session's brief to fix four findings of a review of the order gateway on accounts kept for agents (F1 to F4), under decisions D-279, D-281 and D-292, docs/DESIGN.md at f398d0ac, 2026-12-24
  recorded_at: '2026-12-24T17:07:33.478Z'
semantic_inventory:
  - claim_key: CLAIM-19D223411D110C8C
    claim_text: A fief isn't suspended for being short by the ledger while the broker's figures cover what the account's fiefs need, whatever was booked lately and may be missing from them
    role: descriptive
    status: missing
    span:
      start: 0
      end: 172
    subjects:
      - execution.unimported-cash
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4bd9d07fd448ed55074241c80c94987c4a3130c8355117d6d5f8be424ad13e45
logic_claims:
  - CLAIM-19D223411D110C8C
id: REQ-execution-unimported-cash-suspends-none
type: req
---
A fief isn't suspended for being short by the ledger while the broker's figures cover what the account's fiefs need, whatever was booked lately and may be missing from them.

## Context

A deposit may be at the broker before it is imported, or be imported with a new lease between two readings of one comparison. A false suspension costs the owner a signature.

## Source

> **[D-281]** A buy of the gateway's whose fill hasn't arrived looks like a surplus too, so cash or units count as a direct trade's only once no order carrying the reference explains them. [...] A fief is short of cash when the account's cash in a currency no longer covers what its fiefs still have to spend in it, and short of holdings when the account holds fewer units of an instrument than its fiefs do.

Author decision D-281 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review's findings, 2026-12-24.