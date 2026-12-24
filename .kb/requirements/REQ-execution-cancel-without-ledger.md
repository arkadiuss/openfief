---
title: A kill's cancels need nothing but the broker
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
  - decision:D-248
semantic_text: A kill cancels the orders of the agents in its scope that the broker lists, by their client references, without waiting for the ledger, the rules, the outbox, the database or another account's broker.
rationale: Cancellations still go through when everything else is unavailable (D-248).
origin:
  kind: agent
  ref: The coordinator session's brief to fix what an independent review of the order gateway found, under author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, 2026-12-23
  recorded_at: '2026-12-23T23:34:57.652Z'
semantic_inventory:
  - claim_key: CLAIM-528D682455382979
    claim_text: A kill cancels the orders of the agents in its scope that the broker lists, by their client references, without waiting for the ledger, the rules, the outbox, the database or another account's broker
    role: descriptive
    status: missing
    span:
      start: 0
      end: 199
    subjects:
      - execution.cancel_without_ledger
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 184a91d7f47e79a1b18c6ae5d4d589063d23081b8e680474f231bcdf5df6bfdb
logic_claims:
  - CLAIM-528D682455382979
id: REQ-execution-cancel-without-ledger
type: req
---
A kill cancels the orders of the agents in its scope that the broker lists, by their client references, without waiting for the ledger, the rules, the outbox, the database or another account's broker.

## Context

Cancellations still go through when everything else is unavailable (D-248).

## Source

> **[D-248]** If the budget ledger, the rules, the audit log or the reconciliation state is unavailable or stale, the gateway rejects every new intent. Cancellations still go through.

The coordinator session's brief to fix what an independent review of the order gateway found, under author decisions D-233, D-240, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, 2026-12-23.