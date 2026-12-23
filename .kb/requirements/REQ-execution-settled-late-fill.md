---
title: A missing fill that turns up after its order was settled is booked past its reservation
status: open
semantic_text: A fill the broker confirmed that turns up after the owner settled its order is booked once under its execution ID, whichever source it is read from, with no past_order breach within the confirmed quantity, and with a past_reservation breach in its fief.
tags:
  - control-plane
  - proposal:P-82
firmness: exploratory
origin:
  kind: agent
  ref: Proposal P-82 in docs/proposals/control-plane.md (commit 1801253c), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T16:04:55.890Z'
rationale: Reason not stated beyond the texts quoted in its source
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 983f09f6f923bb8e72c64e726f1712f1417f648bcd7040f478e31b7ea892219b
semantic_inventory:
  - claim_key: CLAIM-60A661DDB1F803BC
    claim_text: A fill the broker confirmed that turns up after the owner settled its order is booked once under its execution ID, whichever source it is read from, with no past_order breach within the confirmed quantity, and with a past_reservation breach in its fief
    role: descriptive
    status: missing
    span:
      start: 0
      end: 252
    subjects:
      - execution.missing_fill_found
logic_claims:
  - CLAIM-60A661DDB1F803BC
id: REQ-execution-settled-late-fill
type: req
---
A fill the broker confirmed that turns up after the owner settled its order is booked once under its execution ID, whichever source it is read from, with no past_order breach within the confirmed quantity, and with a past_reservation breach in its fief.

## Context

Reason not stated beyond the texts quoted below.

## Source

> An order the broker over-reports. A broker may confirm a cancelled order as filled for more than the fills it ever delivers, which leaves the order unable to commit and its reservation open (D-249). A later confirmation from the broker for the same order corrects an earlier one: down to no less than what has been booked, up to no more than the order. Each correction is kept as its own record and audited. An older confirmation delivered again doesn't undo a newer one: the broker's own time decides where it gives one, and otherwise the order in which the connector received them. If none comes, nothing is released on a timer. Reconciliation shows the difference from the broker's holdings (D-247), and the owner settles the order at what has been booked, which releases the rest and is the owner's audited action. Settling is the one exception to a cancellation releasing only what the broker confirms unfilled (D-249). A missing fill that turns up afterwards, from the broker or in the account's imported transactions under its execution ID, is still booked, as any fill is.

P-82, docs/DESIGN.md and docs/proposals/control-plane.md.