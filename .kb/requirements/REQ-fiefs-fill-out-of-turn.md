---
title: A fill whose reservation is released is booked to its fief as past the reservation, and one for a fief handed over or closed is returned as outside it
status: open
semantic_text: A fill whose reservation is released, as after its order's commit, is booked to an active, suspended or not yet handed over revoked fief as one its reservation held nothing for, with a past_reservation breach that suspends an active fief; a fill for a fief whose holdings are handed over, or that is closed, leaves the fief as it is and is returned, with no error, as belonging on the account outside any fief, for the caller to book there and raise an attention item for; a fill already booked to the fief changes nothing in any state.
tags:
  - control-plane
  - decision:D-247
  - decision:D-239
firmness: exploratory
origin:
  kind: agent
  ref: D-235, D-236, D-239, D-246, D-247, D-249, D-265 and D-267 to D-274 in docs/DESIGN.md as c35f7ad2 adopts them, with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T14:02:18.980Z'
rationale: Reason not stated beyond the texts quoted in its source
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 43dc77f91e465c232f869805a5c66e85aacfa052b58df6bebcf5a8b0f7ad32bb
semantic_inventory:
  - claim_key: CLAIM-217D32D802AA7E44
    claim_text: A fill whose reservation is released, as after its order's commit, is booked to an active, suspended or not yet handed over revoked fief as one its reservation held nothing for, with a past_reservation breach that suspends an active fief
    role: descriptive
    status: missing
    span:
      start: 0
      end: 237
    subjects:
      - fiefs.fill_out_of_turn
  - claim_key: CLAIM-39C801AD8254F8D2
    claim_text: a fill for a fief whose holdings are handed over, or that is closed, leaves the fief as it is and is returned, with no error, as belonging on the account outside any fief, for the caller to book there and raise an attention item for
    role: descriptive
    status: missing
    span:
      start: 239
      end: 471
    subjects:
      - fiefs.fill_out_of_turn
  - claim_key: CLAIM-5CB874706CB5D328
    claim_text: a fill already booked to the fief changes nothing in any state
    role: descriptive
    status: missing
    span:
      start: 473
      end: 535
    subjects:
      - fiefs.fill_out_of_turn
logic_claims:
  - CLAIM-217D32D802AA7E44
  - CLAIM-39C801AD8254F8D2
  - CLAIM-5CB874706CB5D328
id: REQ-fiefs-fill-out-of-turn
type: req
---
A fill whose reservation is released, as after its order's commit, is booked to an active, suspended or not yet handed over revoked fief as one its reservation held nothing for, with a past_reservation breach that suspends an active fief; a fill for a fief whose holdings are handed over, or that is closed, leaves the fief as it is and is returned, with no error, as belonging on the account outside any fief, for the caller to book there and raise an attention item for; a fill already booked to the fief changes nothing in any state.

## Context

Reason not stated beyond the texts quoted below.

## Source

> The gateway compares the ledger with the broker's cash, holdings and open orders after every fill and on a schedule, and any unexplained difference suspends the affected fief. A fill is the broker's fact and is always booked: whole, its fee netted against its own proceeds, and keyed by the broker's execution ID, so a repeat changes nothing. A fill priced past its limit, larger than what is left of its order or its reservation, or selling more than the fief holds is still booked, and suspends the fief. A fief's own requests are refused when they would pass its lease; a cancellation never does. A fill for a fief that has been handed over or closed is booked on its account, outside any fief, and raises an attention item (D-130).
>
> A fief's lifecycle:

D-247, D-239, docs/DESIGN.md and docs/proposals/control-plane.md.