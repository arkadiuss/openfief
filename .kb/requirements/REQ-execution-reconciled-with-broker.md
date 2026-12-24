---
title: An account is compared with the broker, and a difference that stays suspends its fief
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-233
  - decision:D-247
semantic_text: The orders, holdings and cash of an account are compared with the broker's after every fill and on a schedule; a difference that stays suspends the fief it is of and is kept with both numbers; what the account has above the fiefs' share is the owner's and no difference.
rationale: D-247 asks for the comparison and the suspension. The owner's own holdings are in the same account and the broker doesn't tell them apart, and the two sides can't be read at one moment, so only a shortage that stays can count.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, sixth round, after the fifth review and D-293, 2026-12-24
  recorded_at: '2026-12-24T09:52:43.801Z'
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
  - claim_key: CLAIM-D3ABD2E9F83386A5
    claim_text: a difference that stays suspends the fief it is of and is kept with both numbers
    role: descriptive
    status: missing
    span:
      start: 111
      end: 191
    subjects:
      - execution.reconciliation
  - claim_key: CLAIM-6740268797CC05D3
    claim_text: what the account has above the fiefs' share is the owner's and no difference
    role: descriptive
    status: missing
    span:
      start: 193
      end: 269
    subjects:
      - execution.reconciliation
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 37cf1b4b293dccd57d245525b7e060822b927691df7ccc39a9cce39cc8a4cbb7
logic_claims:
  - CLAIM-678B799153FD314F
  - CLAIM-D3ABD2E9F83386A5
  - CLAIM-6740268797CC05D3
id: REQ-execution-reconciled-with-broker
type: req
---
The orders, holdings and cash of an account are compared with the broker's after every fill and on a schedule; a difference that stays suspends the fief it is of and is kept with both numbers; what the account has above the fiefs' share is the owner's and no difference.

## Context

D-247 asks for the comparison and the suspension. The owner's own holdings are in the same account and the broker doesn't tell them apart, and the two sides can't be read at one moment, so only a shortage that stays can count.

## Source

> **[D-247]** The gateway compares the ledger with the broker's cash, holdings and open orders after every fill and on a schedule, and any unexplained difference suspends the affected fief.

Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23.