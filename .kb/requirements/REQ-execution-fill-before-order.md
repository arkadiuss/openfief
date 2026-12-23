---
title: A fill of an intent with no order proves a routed intent's order, is past the order of a rejected one, and is unexplained for one never routed
status: open
semantic_text: A fill the broker reports for a routed intent before its acceptance, or before a hand-placed order is handed in, starts the intent's order as working and is booked against it, raising no breach by that alone; one after the broker's rejection starts the order as cancelled and is booked with a past_order breach that marks it for the reconciler; one for an intent never routed is returned as unexplained with nothing booked and no error; an invalid fill or an order that is not the intent's is refused.
tags:
  - control-plane
  - decision:D-247
  - decision:D-249
firmness: exploratory
origin:
  kind: agent
  ref: D-235, D-236, D-239, D-246, D-247, D-249, D-265 and D-267 to D-274 in docs/DESIGN.md as c35f7ad2 adopts them, with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T14:02:14.653Z'
rationale: Reason not stated beyond the texts quoted in its source
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8a3098dbcae04bc9b0d971456ee7e65c83d9278f501eade1d718ab518e66dc33
semantic_inventory:
  - claim_key: CLAIM-4BC5B7513D035175
    claim_text: A fill the broker reports for a routed intent before its acceptance, or before a hand-placed order is handed in, starts the intent's order as working and is booked against it, raising no breach by that alone
    role: normative
    status: missing
    span:
      start: 0
      end: 207
    subjects:
      - execution.fill_without_order
  - claim_key: CLAIM-E99E49F85FC3CAE0
    claim_text: one after the broker's rejection starts the order as cancelled and is booked with a past_order breach that marks it for the reconciler
    role: descriptive
    status: missing
    span:
      start: 209
      end: 343
    subjects:
      - execution.fill_without_order
  - claim_key: CLAIM-947BA85446B089B6
    claim_text: one for an intent never routed is returned as unexplained with nothing booked and no error
    role: descriptive
    status: missing
    span:
      start: 345
      end: 435
    subjects:
      - execution.fill_without_order
  - claim_key: CLAIM-6802A7013184A772
    claim_text: an invalid fill or an order that is not the intent's is refused
    role: descriptive
    status: missing
    span:
      start: 437
      end: 500
    subjects:
      - execution.fill_without_order
logic_claims:
  - CLAIM-4BC5B7513D035175
  - CLAIM-E99E49F85FC3CAE0
  - CLAIM-947BA85446B089B6
  - CLAIM-6802A7013184A772
id: REQ-execution-fill-before-order
type: req
---
A fill the broker reports for a routed intent before its acceptance, or before a hand-placed order is handed in, starts the intent's order as working and is booked against it, raising no breach by that alone; one after the broker's rejection starts the order as cancelled and is booked with a past_order breach that marks it for the reconciler; one for an intent never routed is returned as unexplained with nothing booked and no error; an invalid fill or an order that is not the intent's is refused.

## Context

Reason not stated beyond the texts quoted below.

## Source

> The gateway compares the ledger with the broker's cash, holdings and open orders after every fill and on a schedule, and any unexplained difference suspends the affected fief. A fill is the broker's fact and is always booked: whole, its fee netted against its own proceeds, and keyed by the broker's execution ID, so a repeat changes nothing. A fill priced past its limit, larger than what is left of its order or its reservation, or selling more than the fief holds is still booked, and suspends the fief. A fief's own requests are refused when they would pass its lease; a cancellation never does. A fill for a fief that has been handed over or closed is booked on its account, outside any fief, and raises an attention item (D-130).
>
> An intent's lifecycle, and that of the order it becomes:

D-247, D-249, docs/DESIGN.md and docs/proposals/control-plane.md.