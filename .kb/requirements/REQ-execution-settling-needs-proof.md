---
title: The owner's word frees an order's money only when the order can't be open or filled further
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-247
  - decision:D-249
  - decision:D-292
semantic_text: On the owner's word the money of an order is released only once the comparisons with the broker have confirmed that it doesn't know the order or that the order's cancel left fills missing; it stays held while the account's units of the instrument or its cash in the currency aren't exactly what the ledger says.
rationale: An empty answer proves nothing while the broker's list lags, and money given back for an order that is filled after all is spent twice, past the lease (GR-6). In an account kept for agents, whatever the ledger can't explain may be the order's own fill.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway on accounts kept for agents, after decisions D-280, D-281, D-287, D-292 and D-294, docs/DESIGN.md at 760f1322, 2026-12-24
  recorded_at: '2026-12-24T13:39:25.952Z'
semantic_inventory:
  - claim_key: CLAIM-D9434744E4C42117
    claim_text: On the owner's word the money of an order is released only once the comparisons with the broker have confirmed that it doesn't know the order or that the order's cancel left fills missing
    role: descriptive
    status: missing
    span:
      start: 0
      end: 187
    subjects:
      - execution.settling_needs_proof
  - claim_key: CLAIM-E1DE9064C2F1B1D4
    claim_text: it stays held while the account's units of the instrument or its cash in the currency aren't exactly what the ledger says
    role: descriptive
    status: missing
    span:
      start: 189
      end: 310
    subjects:
      - execution.settling_needs_proof
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 60abcf8c56d4c1f08c51dfa33e9a879e24b4a8dab0e86338871bc150be379df4
logic_claims:
  - CLAIM-D9434744E4C42117
  - CLAIM-E1DE9064C2F1B1D4
id: REQ-execution-settling-needs-proof
type: req
---
On the owner's word the money of an order is released only once the comparisons with the broker have confirmed that it doesn't know the order or that the order's cancel left fills missing; it stays held while the account's units of the instrument or its cash in the currency aren't exactly what the ledger says.

## Context

An empty answer proves nothing while the broker's list lags, and money given back for an order that is filled after all is spent twice, past the lease (GR-6). In an account kept for agents, whatever the ledger can't explain may be the order's own fill.

## Source

> **[D-292]** Unaccounted orders for the same instrument on one account are settled together in one step, since a buy and a sale could each hide the other's fill. Settling is refused while any of them may still be open, and unless, with all of them taken as unfilled, the account's units of that instrument and its cash in that currency match the ledger (D-280)

Author decisions D-279, D-280 and D-292 in section 4 of docs/DESIGN.md, with the coordinator session's brief for accounts kept for agents, 2026-12-24.