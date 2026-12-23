---
title: A cancel is entered on the broker's confirmation, releasing only what it confirms unfilled, and a cancelled or filled order still books late fills
status: open
firmness: exploratory
tags:
  - control-plane
  - proposal:P-25
origin:
  kind: agent
  ref: Proposal P-25 of docs/proposals/control-plane.md, pending the author's decision; design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23
  recorded_at: '2026-12-23T02:37:58.677Z'
semantic_text: An order is cancelled on the broker's cancel confirmation, which carries the cumulative filled quantity; only what the confirmation shows unfilled is released, and the reservation for the confirmed-filled units stays held until their fills are booked; a cancelled or filled order accepts a late fill, and one within the confirmed quantity is booked against the held reservation with no breach; a fill beyond the confirmed quantity, or beyond a filled order's quantity, is booked with a past_order breach, suspends the fief and marks the order for the reconciler.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7714cf87c0d2aa44053eb49cabdfcd6a524f9188d258052aed5b3c4583a9f359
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
  - claim_key: CLAIM-59091B887A837BEB
    claim_text: a cancelled or filled order accepts a late fill, and one within the confirmed quantity is booked against the held reservation with no breach
    role: descriptive
    status: missing
    span:
      start: 252
      end: 392
    subjects:
      - execution.late_fills
  - claim_key: CLAIM-F5D069C763A9471A
    claim_text: a fill beyond the confirmed quantity, or beyond a filled order's quantity, is booked with a past_order breach, suspends the fief and marks the order for the reconciler
    role: descriptive
    status: missing
    span:
      start: 394
      end: 561
    subjects:
      - execution.late_fills
logic_claims:
  - CLAIM-84458D89E64DE5EA
  - CLAIM-5AB2E7A2B63376DC
  - CLAIM-59091B887A837BEB
  - CLAIM-F5D069C763A9471A
rationale: Reason not stated
id: REQ-execution-late-fills
type: req
---
An order is cancelled on the broker's cancel confirmation, which carries the cumulative filled quantity; only what the confirmation shows unfilled is released, and the reservation for the confirmed-filled units stays held until their fills are booked; a cancelled or filled order accepts a late fill, and one within the confirmed quantity is booked against the held reservation with no breach; a fill beyond the confirmed quantity, or beyond a filled order's quantity, is booked with a past_order breach, suspends the fief and marks the order for the reconciler.

## Context

The behaviour follows proposal P-25 of docs/proposals/control-plane.md, which is not a decision; the design session ruled on the implementer's questions about it. This requirement is exploratory, records no approval, and stands only until the author decides it, when it is confirmed, changed or closed. Reason not stated beyond the ruling's own text.

## Source

> Cancelled is entered on the broker's cancel confirmation, which carries the cumulative filled quantity. Release only what the broker confirms unfilled. The reservation for the confirmed-filled units stays held until their fills are booked. The order machine accepts fills in cancelled and filled. A late fill within the confirmed quantity is normal: book it against the held reservation, with no breach. A fill beyond the confirmed quantity, or beyond the order's quantity once filled, is booked with a past_order breach, suspends the fief, and is marked for the reconciler.

Design session rulings on the implementer's questions about partial sell fills, sales past the holdings, late fills and the hand-over, 2026-12-23.
