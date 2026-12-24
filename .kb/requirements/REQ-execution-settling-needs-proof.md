---
title: The owner's word frees an order's money only when the order can't be open or filled further
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-247
  - decision:D-249
semantic_text: On the owner's word the money of an order is released only once the comparisons with the broker have confirmed that it doesn't know the order or that the order's cancel left fills missing; it stays held while the account's units of the instrument aren't those of the fiefs and the ones the owner says are theirs.
rationale: An empty answer proves nothing while the broker's list lags, and money given back for an order that is filled after all is spent twice, past the lease (GR-6). Units nobody can explain may be the order's own fill.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, second round, after decisions D-245, D-247, D-249, D-275 and D-279, docs/DESIGN.md at 8521efa8, 2026-12-24
  recorded_at: '2026-12-24T01:31:39.955Z'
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
  - claim_key: CLAIM-D1091855A8E41E22
    claim_text: it stays held while the account's units of the instrument aren't those of the fiefs and the ones the owner says are theirs
    role: descriptive
    status: missing
    span:
      start: 189
      end: 311
    subjects:
      - execution.settling_needs_proof
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e18a97b6d01b3c7f40a2bd954a34313abbc141eaa7d160225757de59ee8857a4
logic_claims:
  - CLAIM-D9434744E4C42117
  - CLAIM-D1091855A8E41E22
id: REQ-execution-settling-needs-proof
type: req
---
On the owner's word the money of an order is released only once the comparisons with the broker have confirmed that it doesn't know the order or that the order's cancel left fills missing; it stays held while the account's units of the instrument aren't those of the fiefs and the ones the owner says are theirs.

## Context

An empty answer proves nothing while the broker's list lags, and money given back for an order that is filled after all is spent twice, past the lease (GR-6). Units nobody can explain may be the order's own fill.

## Source

> **[D-247]** The gateway compares the ledger with the broker's cash, holdings and open orders after every fill and on a schedule, and any unexplained difference suspends the affected fief.

Coordinator session's brief for the order gateway, second round, after decisions D-245, D-247, D-249, D-275 and D-279, docs/DESIGN.md at 8521efa8, 2026-12-24.