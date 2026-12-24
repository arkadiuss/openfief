---
title: An account is compared with the broker, and a difference that stays suspends its fief
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-233
  - decision:D-247
semantic_text: The orders, holdings and cash of an account are compared with the broker's after every fill and on a schedule; a difference that stays suspends the fief it is of and is kept with both numbers.
rationale: D-247 asks for the comparison and the suspension. The two sides can't be read at one moment, so only a difference that stays can count. What a difference of the account itself does is a requirement of its own since D-280 keeps the account for agents.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T12:54:52.939Z'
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
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ec33a1c7178afcb953468f255c9a12df71c632d7b6ad7f7f92ca508851c45566
logic_claims:
  - CLAIM-678B799153FD314F
  - CLAIM-D3ABD2E9F83386A5
id: REQ-execution-reconciled-with-broker
type: req
---
The orders, holdings and cash of an account are compared with the broker's after every fill and on a schedule; a difference that stays suspends the fief it is of and is kept with both numbers.

## Context

D-247 asks for the comparison and the suspension. The two sides can't be read at one moment, so only a difference that stays can count. What a difference of the account itself does is a requirement of its own since D-280 keeps the account for agents.

## Source

> **[D-247]** The gateway compares the ledger with the broker's cash, holdings and open orders after every fill and on a schedule, and any unexplained difference suspends the affected fief.

Author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the order gateway, 2026-12-23.