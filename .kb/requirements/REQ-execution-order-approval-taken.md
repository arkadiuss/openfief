---
title: A slow market holds up nothing while an order is approved
status: open
firmness: exploratory
tags:
  - execution
  - approvals
semantic_text: While it takes the approval of an order, the core must read the fief's rules and the market data before it holds any lock, for at most four seconds, and must leave the request waiting when they don't come in that time.
rationale: A kill waits for whatever holds the fief. The approvals cut a taker off after ten seconds without saying why, so the core gives up before that. Four seconds is the agent's choice.
origin:
  kind: agent
  ref: Coordinator session's brief to join the approvals to the fiefs, 2026-12-25
  recorded_at: '2026-12-25T15:19:40.229Z'
semantic_inventory:
  - claim_key: CLAIM-026CD99BC9257A5C
    claim_text: While it takes the approval of an order, the core must read the fief's rules
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 76
    subjects:
      - execution.order_approval_taken
  - claim_key: CLAIM-E8364830D80A7B26
    claim_text: the market data before it holds any lock, for at most four seconds, and must leave the request waiting when they don't come in that time
    role: normative
    status: ontology_gap
    span:
      start: 81
      end: 217
    subjects:
      - execution.order_approval_taken
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ea61e2f624f3be59ff9868a59c9274067eb2641f7c587506d80cb0a8a826ad2a
logic_claims:
  - CLAIM-026CD99BC9257A5C
  - CLAIM-E8364830D80A7B26
id: REQ-execution-order-approval-taken
type: req
---
While it takes the approval of an order, the core must read the fief's rules and the market data before it holds any lock, for at most four seconds, and must leave the request waiting when they don't come in that time.

## Context

A kill waits for whatever holds the fief. The approvals cut a taker off after ten seconds without saying why, so the core gives up before that. Four seconds is the agent's choice.

## Source

> with a taker that reads the market before any lock, with a limit well under 10 s; a miss is "not taken" (D-277)

Coordinator session's brief to join the approvals to the fiefs, 2026-12-25; D-277.