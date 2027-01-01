---
title: A written review is entered in the audit log without its text
status: open
firmness: exploratory
tags:
  - identity
  - decision:D-211
  - decision:D-298
semantic_text: Writing a review must enter the fief, the wake and the thesis version in the audit log in the same transaction, and never its text.
rationale: D-211 has an entry of every change of state without a secret or a text. This requirement is exploratory, for the author to confirm.
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01
  recorded_at: '2027-01-01T17:28:07.000Z'
semantic_inventory:
  - claim_key: CLAIM-7D4D187D1621F64D
    claim_text: Writing a review must enter the fief, the wake and the thesis version in the audit log in the same transaction, and never its text
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 130
    subjects:
      - identity.review_audit
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7e3c2c95d57a28d2d05410efd33f16dc86e49d1b1d567a2da00d4e3e88d3776d
logic_claims:
  - CLAIM-7D4D187D1621F64D
id: REQ-identity-agent-review-audit
type: req
---
Writing a review must enter the fief, the wake and the thesis version in the audit log in the same transaction, and never its text.

## Context

D-211 has an entry of every change of state without a secret or a text. This requirement is exploratory, for the author to confirm.

## Source

docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01.