---
title: 'An older confirmation delivered again doesn''t undo a newer one: the broker''s own time decides where it gives one, and otherwise the order in which the connector received them.'
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-279#3
origin:
  kind: import
  ref: design-decisions:D-279#3
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: 'An older confirmation delivered again doesn''t undo a newer one: the broker''s own time decides where it gives one, and otherwise the order in which the connector received them.'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 956414e471b25d37b7c4ec4aa807164755a7d2b6cc8f49ab55fd12268b7ea4fd
semantic_inventory:
  - claim_key: CLAIM-03FAC70486112B3D
    claim_text: 'An older confirmation delivered again doesn''t undo a newer one: the broker''s own time decides where it gives one, and otherwise the order in which the connector received them'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 174
    subjects:
      - execution.confirmation_order
logic_claims:
  - CLAIM-03FAC70486112B3D
id: REQ-decision-d279-3-older-confirmation-undoes-nothing
type: req
---
An older confirmation delivered again doesn't undo a newer one: the broker's own time decides where it gives one, and otherwise the order in which the connector received them.

## Context

Reason not stated beyond the decision's own text.

## Source

> A broker may confirm a cancelled order as filled for more than the fills it ever delivers, which leaves the order unable to commit. A later confirmation from the broker for the same order corrects an earlier one, down to no less than what has been booked and up to no more than the order. Each correction is kept as its own record and audited, and an older confirmation delivered again doesn't undo a newer one: the broker's own time decides where it gives one, and otherwise the order in which the connector received them. If no correction comes, nothing is released on a timer: reconciliation shows the difference from the broker's holdings (D-247), and the owner settles the order at what has been booked, which releases the rest. Settling is the owner's audited action, and the one exception to a cancellation releasing only what the broker confirms unfilled (D-249). A missing fill that turns up afterwards, from the broker or in the account's imported transactions under its execution ID, is still booked.

docs/DESIGN.md, D-279.