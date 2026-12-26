---
title: A doubtful transaction is held for the owner
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-291
semantic_text: A transaction that fits marked orders of several fiefs, or was asked about for an intent of another fief, or fits one in all but the limit or the day, fills nothing until the owner answers which order it is.
rationale: Each fief has its own agent and lease, so a wrong guess books one agent's trade to another and may suspend a fief for it.
origin:
  kind: agent
  ref: Coordinator session's review of the orders placed by hand, 2026-12-26
  recorded_at: '2026-12-26T02:25:35.518Z'
semantic_inventory:
  - claim_key: CLAIM-ED9934CC30585922
    claim_text: A transaction that fits marked orders of several fiefs, or was asked about for an intent of another fief, or fits one in all but the limit or the day, fills nothing until the owner answers which order it is
    role: descriptive
    status: missing
    span:
      start: 0
      end: 206
    subjects:
      - execution.hand_doubtful_transaction
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 66f4978ff341e1c273ea14301a44e45a5dc7af291880380fa4e3322dae28b073
logic_claims:
  - CLAIM-ED9934CC30585922
id: REQ-execution-hand-doubtful
type: req
---
A transaction that fits marked orders of several fiefs, or was asked about for an intent of another fief, or fits one in all but the limit or the day, fills nothing until the owner answers which order it is.

## Context

Each fief has its own agent and lease, so a wrong guess books one agent's trade to another and may suspend a fief for it.

## Source

> **[D-291]** In manual mode (D-235) the intent keeps its reservation while it waits. The owner marks it placed, and the imported transaction that matches its instrument, side and quantity within five calendar days becomes its fill, at the price and fee the import reports.

docs/DESIGN.md, D-291, with the coordinator session's review of 2026-12-26.