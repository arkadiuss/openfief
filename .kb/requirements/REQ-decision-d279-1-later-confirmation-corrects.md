---
title: A later confirmation from the broker for the same order corrects an earlier one, down to no less than what has been booked and up to no more than the order.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-279#1
origin:
  kind: import
  ref: design-decisions:D-279#1
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: A later confirmation from the broker for the same order corrects an earlier one, down to no less than what has been booked and up to no more than the order.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 0c41cbdc57b6010ef44c87163f3f1fd62df302e2dfb87f7f867080d7c659341b
semantic_inventory:
  - claim_key: CLAIM-0792D180B74C6445
    claim_text: A later confirmation from the broker for the same order corrects an earlier one, down to no less than what has been booked and up to no more than the order
    role: descriptive
    status: missing
    span:
      start: 0
      end: 155
    subjects:
      - execution.later_confirmation
logic_claims:
  - CLAIM-0792D180B74C6445
id: REQ-decision-d279-1-later-confirmation-corrects
type: req
---
A later confirmation from the broker for the same order corrects an earlier one, down to no less than what has been booked and up to no more than the order.

## Context

Reason not stated beyond the decision's own text.

## Source

> A broker may confirm a cancelled order as filled for more than the fills it ever delivers, which leaves the order unable to commit. A later confirmation from the broker for the same order corrects an earlier one, down to no less than what has been booked and up to no more than the order. Each correction is kept as its own record and audited, and an older confirmation delivered again doesn't undo a newer one: the broker's own time decides where it gives one, and otherwise the order in which the connector received them. If no correction comes, nothing is released on a timer: reconciliation shows the difference from the broker's holdings (D-247), and the owner settles the order at what has been booked, which releases the rest. Settling is the owner's audited action, and the one exception to a cancellation releasing only what the broker confirms unfilled (D-249). A missing fill that turns up afterwards, from the broker or in the account's imported transactions under its execution ID, is still booked.

docs/DESIGN.md, D-279.