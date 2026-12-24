---
title: By default, reconciliation is stale once the last completed comparison of a fief's account is more than 15 minutes old.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-286#1
origin:
  kind: import
  ref: design-decisions:D-286#1
  approved_by: author, 2026-12-24
  recorded_at: '2026-12-24T10:29:56.000Z'
approved_by: author, 2026-12-24
semantic_text: By default, reconciliation is stale once the last completed comparison of a fief's account is more than 15 minutes old.
semantic_inventory:
  - claim_key: CLAIM-C07AB026909EB947
    claim_text: By default, reconciliation is stale once the last completed comparison of a fief's account is more than 15 minutes old
    role: descriptive
    status: missing
    span:
      start: 0
      end: 118
    subjects:
      - execution.staleness_default
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c8ef3238f94ad4bd015aefc44d4eda208cca0eedcb25661a378111ea3e3c2ecb
logic_claims:
  - CLAIM-C07AB026909EB947
id: REQ-decision-d286-1-stale-after-15-minutes
type: req
---
By default, reconciliation is stale once the last completed comparison of a fief's account is more than 15 minutes old.

## Context

Reason not stated beyond the decision's own text.

## Source

> Reconciliation is stale (D-248) once the last completed comparison of a fief's account is more than 15 minutes old.

docs/DESIGN.md, D-286.