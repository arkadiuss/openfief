---
title: Approvals need PostgreSQL 17 or newer; on an older version OpenFief refuses to switch them on.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-296#1
origin:
  kind: import
  ref: design-decisions:D-296#1
  approved_by: author, 2026-12-24
  recorded_at: '2026-12-24T10:41:05.000Z'
approved_by: author, 2026-12-24
semantic_text: Approvals need PostgreSQL 17 or newer; on an older version OpenFief refuses to switch them on.
semantic_inventory:
  - claim_key: CLAIM-29BFFE25228D6D8A
    claim_text: Approvals need PostgreSQL 17 or newer
    role: descriptive
    status: missing
    span:
      start: 0
      end: 37
    subjects:
      - approval.database_version
  - claim_key: CLAIM-86BB319CA6B438B8
    claim_text: on an older version OpenFief refuses to switch them on
    role: descriptive
    status: missing
    span:
      start: 39
      end: 93
    subjects:
      - approval.database_version
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 3bd19292d74f3e12f0391c0c1208e212729ab846a475a905bdebacdc8a49630e
logic_claims:
  - CLAIM-29BFFE25228D6D8A
  - CLAIM-86BB319CA6B438B8
id: REQ-decision-d296-1-approvals-need-postgresql-17
type: req
---
Approvals need PostgreSQL 17 or newer; on an older version OpenFief refuses to switch them on.

## Context

Reason not stated beyond the decision's own text.

## Source

> Approvals (D-244) need PostgreSQL 17 or newer, which can end a transaction that runs too long whatever it is doing; on an older version OpenFief refuses to switch them on.

docs/DESIGN.md, D-296.