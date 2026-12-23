---
title: The owner can settle a cancelled order whose confirmed fills are missing at what is booked, and no timer does
status: open
semantic_text: Only the owner settles a cancelled order at what is booked, and only while fills its cancel confirmed are missing; settling returns the units booked, confirmed and missing, keeps the broker's figure, and lets the order commit, or its intent be released when nothing is booked, so that the rest of its reservation is released; nothing settles an order on a timer.
tags:
  - control-plane
  - proposal:P-82
firmness: exploratory
origin:
  kind: agent
  ref: Proposal P-82 in docs/proposals/control-plane.md (commit 1801253c), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T16:04:50.596Z'
rationale: Reason not stated beyond the texts quoted in its source
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 3dcd752e78b743af5686185d79fb1ab5b6275728dd60e5a243641d5f98f2fd06
semantic_inventory:
  - claim_key: CLAIM-49A11B3B51BE10E1
    claim_text: Only the owner settles a cancelled order at what is booked, and only while fills its cancel confirmed are missing
    role: descriptive
    status: missing
    span:
      start: 0
      end: 113
    subjects:
      - execution.owner_settlement
  - claim_key: CLAIM-42A49678492A9611
    claim_text: settling returns the units booked, confirmed and missing, keeps the broker's figure, and lets the order commit, or its intent be released when nothing is booked, so that the rest of its reservation is released
    role: rationale
    status: nonlogical
    span:
      start: 115
      end: 324
    subjects:
      - execution.owner_settlement
  - claim_key: CLAIM-F2048177E20D76F5
    claim_text: nothing settles an order on a timer
    role: descriptive
    status: missing
    span:
      start: 326
      end: 361
    subjects:
      - execution.owner_settlement
logic_claims:
  - CLAIM-49A11B3B51BE10E1
  - CLAIM-F2048177E20D76F5
id: REQ-execution-owner-settles
type: req
---
Only the owner settles a cancelled order at what is booked, and only while fills its cancel confirmed are missing; settling returns the units booked, confirmed and missing, keeps the broker's figure, and lets the order commit, or its intent be released when nothing is booked, so that the rest of its reservation is released; nothing settles an order on a timer.

## Context

Reason not stated beyond the texts quoted below.

## Source

> An order the broker over-reports. A broker may confirm a cancelled order as filled for more than the fills it ever delivers, which leaves the order unable to commit and its reservation open (D-249). A later confirmation from the broker for the same order corrects an earlier one: down to no less than what has been booked, up to no more than the order. Each correction is kept as its own record and audited. An older confirmation delivered again doesn't undo a newer one: the broker's own time decides where it gives one, and otherwise the order in which the connector received them. If none comes, nothing is released on a timer. Reconciliation shows the difference from the broker's holdings (D-247), and the owner settles the order at what has been booked, which releases the rest and is the owner's audited action. Settling is the one exception to a cancellation releasing only what the broker confirms unfilled (D-249). A missing fill that turns up afterwards, from the broker or in the account's imported transactions under its execution ID, is still booked, as any fill is.

P-82, docs/DESIGN.md and docs/proposals/control-plane.md.