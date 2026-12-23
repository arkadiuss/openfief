---
title: An account is compared with the broker, and a difference that stays suspends its fief
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-233
  - decision:D-247
semantic_text: The orders, holdings and cash of an account are compared with the broker's after every fill and on a schedule; a difference that stays unchanged suspends the fief it is of and is kept with both numbers; what the account has above the fiefs' share is the owner's and no difference.
rationale: D-247 asks for the comparison and the suspension. The owner's own holdings are in the same account and the broker doesn't tell them apart, and the two sides can't be read at one moment, so only a shortage that stays can count.
origin:
  kind: agent
  ref: Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23
  recorded_at: '2026-12-23T21:05:36.071Z'
semantic_inventory:
  - claim_key: CLAIM-678B799153FD314F
    claim_text: The orders, holdings and cash of an account are compared with the broker's after every fill and on a schedule
    role: descriptive
    status: missing
    span:
      start: 0
      end: 109
    subjects:
      - execution.reconciliation
  - claim_key: CLAIM-AC08CD9FF532E6E1
    claim_text: a difference that stays unchanged suspends the fief it is of and is kept with both numbers
    role: descriptive
    status: missing
    span:
      start: 111
      end: 201
    subjects:
      - execution.reconciliation
  - claim_key: CLAIM-6740268797CC05D3
    claim_text: what the account has above the fiefs' share is the owner's and no difference
    role: descriptive
    status: missing
    span:
      start: 203
      end: 279
    subjects:
      - execution.reconciliation
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8b36afd66846a6d5e228121fa6475d86303e4d235ad11534920776470a48ee26
logic_claims:
  - CLAIM-678B799153FD314F
  - CLAIM-AC08CD9FF532E6E1
  - CLAIM-6740268797CC05D3
id: REQ-execution-reconciled-with-broker
type: req
---
The orders, holdings and cash of an account are compared with the broker's after every fill and on a schedule; a difference that stays unchanged suspends the fief it is of and is kept with both numbers; what the account has above the fiefs' share is the owner's and no difference.

## Context

D-247 asks for the comparison and the suspension. The owner's own holdings are in the same account and the broker doesn't tell them apart, and the two sides can't be read at one moment, so only a shortage that stays can count.

## Source

> **[D-247]** The gateway compares the ledger with the broker's cash, holdings and open orders after every fill and on a schedule, and any unexplained difference suspends the affected fief.

Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23.