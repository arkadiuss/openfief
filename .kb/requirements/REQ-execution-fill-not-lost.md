---
title: A reported fill waits until the ledger has booked or kept it
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-247
semantic_text: The report of a fill of an order the gateway placed is tried again until the ledger has booked or kept the fill, and is never marked as refused; a report of the same fill that says something else is given to the ledger too.
rationale: A fill is money spent, and the broker may report it once. An error that says why the fill isn't the order's can also say that it wasn't stored, so the reason alone doesn't show that the fill is safe.
origin:
  kind: agent
  ref: Coordinator session's brief to merge the budget ledger's follow-ups into the order gateway, under decisions D-245, D-247, D-249 and D-275, docs/DESIGN.md at 8521efa8, 2026-12-24
  recorded_at: '2026-12-24T02:39:11.086Z'
semantic_inventory:
  - claim_key: CLAIM-160C4C88B6C48801
    claim_text: The report of a fill of an order the gateway placed is tried again until the ledger has booked or kept the fill, and is never marked as refused
    role: descriptive
    status: missing
    span:
      start: 0
      end: 143
    subjects:
      - execution.fill_not_lost
  - claim_key: CLAIM-58BFCBD4430EEEC8
    claim_text: a report of the same fill that says something else is given to the ledger too
    role: descriptive
    status: missing
    span:
      start: 145
      end: 222
    subjects:
      - execution.fill_not_lost
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a7ce6c2053e4e2ed322cb78fe5b7051513dc5ddb477109f7f8ea47358310f582
logic_claims:
  - CLAIM-160C4C88B6C48801
  - CLAIM-58BFCBD4430EEEC8
id: REQ-execution-fill-not-lost
type: req
---
The report of a fill of an order the gateway placed is tried again until the ledger has booked or kept the fill, and is never marked as refused; a report of the same fill that says something else is given to the ledger too.

## Context

A fill is money spent, and the broker may report it once. An error that says why the fill isn't the order's can also say that it wasn't stored, so the reason alone doesn't show that the fill is safe.

## Source

> **[D-247]** The gateway compares the ledger with the broker's cash, holdings and open orders after every fill and on a schedule, and any unexplained difference suspends the affected fief. A fill is the broker's fact and is always booked: whole, its fee netted against its own proceeds, and keyed by the broker's execution ID, so a repeat changes nothing. A fill priced past its limit, larger than what is left of its order or its reservation, or selling more than the fief holds is still booked, and suspends the fief. A fief's own requests are refused when they would pass its lease; a cancellation never does. A fill for a fief that has been handed over or closed is booked on its account, outside any fief, and raises an attention item (D-130).

Coordinator session's brief to merge the budget ledger's follow-ups into the order gateway, under decisions D-245, D-247, D-249 and D-275, docs/DESIGN.md at 8521efa8, 2026-12-24.