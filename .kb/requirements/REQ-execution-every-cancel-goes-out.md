---
title: Every cancel is sent, whatever is unavailable
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-248
semantic_text: 'A cancel of one intent''s order is sent to the broker while the audit log, the reconciliation or the ledger is unavailable: the order of an intent the ledger can''t read in time is found on the broker''s list by its reference, no other order is cancelled, and the caller is told what failed, and whether the list had no such order; the core goes on with the cancel until the ledger has stored or refused it.'
rationale: Cancellations still go through when everything else is unavailable (D-248), also for an order that reaches the broker later.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, sixth round, after the fifth review and D-293, 2026-12-24
  recorded_at: '2026-12-24T09:13:04.234Z'
semantic_inventory:
  - claim_key: CLAIM-D29F3819DB424BEA
    claim_text: 'A cancel of one intent''s order is sent to the broker while the audit log, the reconciliation or the ledger is unavailable: the order of an intent the ledger can''t read in time is found on the broker''s list by its reference, no other order is cancelled, and the caller is told what failed, and whether the list had no such order'
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 327
    subjects:
      - execution.cancel_delivery
  - claim_key: CLAIM-A351D10D47825A6E
    claim_text: the core goes on with the cancel until the ledger has stored or refused it
    role: descriptive
    status: missing
    span:
      start: 329
      end: 403
    subjects:
      - execution.cancel_delivery
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c3bba9e35d9d704e42e5c712618675eeaa14bfda3b074a869577ccff23aa69b8
logic_claims:
  - CLAIM-D29F3819DB424BEA
  - CLAIM-A351D10D47825A6E
id: REQ-execution-every-cancel-goes-out
type: req
---
A cancel of one intent's order is sent to the broker while the audit log, the reconciliation or the ledger is unavailable: the order of an intent the ledger can't read in time is found on the broker's list by its reference, no other order is cancelled, and the caller is told what failed, and whether the list had no such order; the core goes on with the cancel until the ledger has stored or refused it.

## Context

Cancellations still go through when everything else is unavailable (D-248), also for an order that reaches the broker later.

## Source

> Every cancellation is still sent, whatever is unavailable (D-248).

The author's decision on orders that wait, 2026-12-24, given in the coordinator session's brief.