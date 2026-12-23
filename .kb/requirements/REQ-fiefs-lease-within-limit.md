---
title: Following proposals P-12 and P-13, pending the author's decision, a fief's usage never exceeds its lease
status: open
firmness: default
semantic_text: Following proposals P-12 and P-13, pending the author's decision, a fief's usage, the notional its reservations hold plus the cost of its holdings' lots plus its fees and losses not won back, never exceeds its lease and no part of it is negative; a reservation, sale or lease change that would break this is refused, a fill moves its cost and fee from its reservation into that usage, and releasing a reservation returns what it still holds.
tags:
  - control-plane
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:11:59.887Z'
semantic_inventory:
  - claim_key: CLAIM-8E88F60D450881AB
    claim_text: Following proposals P-12 and P-13, pending the author's decision, a fief's usage, the notional its reservations hold plus the cost of its holdings' lots plus its fees and losses not won back, never exceeds its lease and no part of it is negative
    role: descriptive
    status: missing
    span:
      start: 0
      end: 245
    subjects:
      - fiefs.lease_usage
  - claim_key: CLAIM-FE3C7934B1BEE28E
    claim_text: a reservation, sale or lease change that would break this is refused, a fill moves its cost and fee from its reservation into that usage, and releasing a reservation returns what it still holds
    role: descriptive
    status: missing
    span:
      start: 247
      end: 440
    subjects:
      - fiefs.lease_usage
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 33ec9bb91691841701ec262fcaa81f8c7ea1d5867e944516a144f85ceb71da7c
logic_claims:
  - CLAIM-8E88F60D450881AB
  - CLAIM-FE3C7934B1BEE28E
id: REQ-fiefs-lease-within-limit
type: req
---
Following proposals P-12 and P-13, pending the author's decision, a fief's usage, the notional its reservations hold plus the cost of its holdings' lots plus its fees and losses not won back, never exceeds its lease and no part of it is negative; a reservation, sale or lease change that would break this is refused, a fill moves its cost and fee from its reservation into that usage, and releasing a reservation returns what it still holds.

## Context

The coordinator session asked for pure domain code for M1's offensive agents, on a branch that does not merge until the author answers the design questions. The behaviour follows a proposal in docs/proposals/control-plane.md, which is not a decision: this requirement is default strength, records no approval, and stands only until the author decides that proposal, when it is confirmed, changed or closed. Reason not stated beyond the proposal's own text.

## Source

> Lease arithmetic (P-12, P-13) as pure decimal functions: available, and reserve; commit on fill, and release on cancel of the unfilled remainder; fees and losses. Usage = reserved notional + cost of the fief's holdings' lots + fees. A property test over random sequences: reserved + committed never exceeds the lease, and nothing goes negative.

Coordinator brief, 2026-12-22.