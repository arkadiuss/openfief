---
title: A cancel is entered on the broker's confirmation, releasing only what it confirms unfilled, a confirmation past the order's quantity raises past_order, and a cancelled or filled order still books late fills
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-247
  - decision:D-249
origin:
  kind: agent
  ref: Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23; design session rulings on cancels, the oversell remainder, the two causes of a suspension and cancel confirmations outside the order's quantity, 2026-12-23
  recorded_at: '2026-12-23T03:27:54.111Z'
semantic_text: An order is cancelled on the broker's cancel confirmation, which carries the cumulative filled quantity; only what the confirmation shows unfilled is released, and the reservation for the confirmed-filled units stays held until their fills are booked; a cancelled, filled, committed or reconciled order accepts a late fill and keeps its state, and one within the confirmed quantity is booked against the held reservation with no breach; a fill beyond the confirmed quantity, beyond a filled order's quantity, or once the order is committed or reconciled, is booked with a past_order breach, suspends the fief and marks the order for the reconciler; a cancel confirmation of more units than the order had is accepted, marks the order for the reconciler and raises a past_order breach that suspends the fief for a reconciliation mismatch, while a negative one is refused as invalid input.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ba946aa7bc02d13bfd0ecffed74ec712cf0b0401822e0c70d8c9aa2b168d270d
semantic_inventory:
  - claim_key: CLAIM-84458D89E64DE5EA
    claim_text: An order is cancelled on the broker's cancel confirmation, which carries the cumulative filled quantity
    role: descriptive
    status: missing
    span:
      start: 0
      end: 103
    subjects:
      - execution.late_fills
  - claim_key: CLAIM-5AB2E7A2B63376DC
    claim_text: only what the confirmation shows unfilled is released, and the reservation for the confirmed-filled units stays held until their fills are booked
    role: descriptive
    status: missing
    span:
      start: 105
      end: 250
    subjects:
      - execution.late_fills
  - claim_key: CLAIM-7C882B8604818A26
    claim_text: a cancelled, filled, committed or reconciled order accepts a late fill and keeps its state, and one within the confirmed quantity is booked against the held reservation with no breach
    role: descriptive
    status: missing
    span:
      start: 252
      end: 435
    subjects:
      - execution.late_fills
  - claim_key: CLAIM-54C6D685BBE7059F
    claim_text: a fill beyond the confirmed quantity, beyond a filled order's quantity, or once the order is committed or reconciled, is booked with a past_order breach, suspends the fief and marks the order for the reconciler
    role: descriptive
    status: missing
    span:
      start: 437
      end: 647
    subjects:
      - execution.late_fills
  - claim_key: CLAIM-1EC49B67BAAD3780
    claim_text: a cancel confirmation of more units than the order had is accepted, marks the order for the reconciler and raises a past_order breach that suspends the fief for a reconciliation mismatch, while a negative one is refused as invalid input
    role: descriptive
    status: missing
    span:
      start: 649
      end: 885
    subjects:
      - execution.late_fills
logic_claims:
  - CLAIM-84458D89E64DE5EA
  - CLAIM-5AB2E7A2B63376DC
  - CLAIM-7C882B8604818A26
  - CLAIM-54C6D685BBE7059F
  - CLAIM-1EC49B67BAAD3780
rationale: Reason not stated
id: REQ-execution-late-fills
type: req
---
An order is cancelled on the broker's cancel confirmation, which carries the cumulative filled quantity; only what the confirmation shows unfilled is released, and the reservation for the confirmed-filled units stays held until their fills are booked; a cancelled, filled, committed or reconciled order accepts a late fill and keeps its state, and one within the confirmed quantity is booked against the held reservation with no breach; a fill beyond the confirmed quantity, beyond a filled order's quantity, or once the order is committed or reconciled, is booked with a past_order breach, suspends the fief and marks the order for the reconciler; a cancel confirmation of more units than the order had is accepted, marks the order for the reconciler and raises a past_order breach that suspends the fief for a reconciliation mismatch, while a negative one is refused as invalid input.

## Context

The author has since decided D-249 in docs/DESIGN.md. This requirement keeps the finer points of the design session's ruling, which the decision doesn't spell out; it is exploratory and records no approval. Reason not stated beyond the ruling's own text.

## Source

> Cancelled is entered on the broker's cancel confirmation, which carries the cumulative filled quantity. Release only what the broker confirms unfilled. The reservation for the confirmed-filled units stays held until their fills are booked. The order machine accepts fills in cancelled and filled. A late fill within the confirmed quantity is normal: book it against the held reservation, with no breach. A fill beyond the confirmed quantity, or beyond the order's quantity once filled, is booked with a past_order breach, suspends the fief, and is marked for the reconciler.

Design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23.

> Cancel confirmation outside 0..Quantity. Above the quantity: accept it, flag ForReconciler, raise past_order, and suspend with reconciliation_mismatch. Negative: still refused, as invalid input; the broker adapter rejects it at the boundary and raises an attention item, so the domain never sees one.

Design session rulings on cancels, the oversell remainder, the two causes of a suspension and cancel confirmations outside the order's quantity, 2026-12-23, as the coordinator session relayed them.