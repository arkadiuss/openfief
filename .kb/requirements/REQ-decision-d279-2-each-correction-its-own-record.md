---
title: Each correction is kept as its own record.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-279#2
origin:
  kind: import
  ref: design-decisions:D-279#2
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T16:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: Each correction is kept as its own record.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: adf4ab795ff1eced49bd8c1ead86dfe73539183d00dd9a3b65d8cbbc804d51ff
semantic_inventory:
  - claim_key: CLAIM-69B20BAD5F7E1AE8
    claim_text: Each correction is kept as its own record
    role: descriptive
    status: missing
    span:
      start: 0
      end: 41
    subjects:
      - execution.correction_record
logic_claims:
  - CLAIM-69B20BAD5F7E1AE8
id: REQ-decision-d279-2-each-correction-its-own-record
type: req
---
Each correction is kept as its own record.

## Context

Reason not stated beyond the decision's own text.

## Source

> A broker may confirm a cancelled order as filled for more than the fills it ever delivers, which leaves the order unable to commit. A later confirmation from the broker for the same order corrects an earlier one, down to no less than what has been booked and up to no more than the order. Each correction is kept as its own record and audited, and an older confirmation delivered again doesn't undo a newer one: the broker's own time decides where it gives one, and otherwise the order in which the connector received them. If no correction comes, nothing is released on a timer: reconciliation shows the difference from the broker's holdings (D-247), and the owner settles the order at what has been booked, which releases the rest. Settling is the owner's audited action, and the one exception to a cancellation releasing only what the broker confirms unfilled (D-249). A missing fill that turns up afterwards, from the broker or in the account's imported transactions under its execution ID, is still booked.

docs/DESIGN.md, D-279.