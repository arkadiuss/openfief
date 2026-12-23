---
title: An intent is rejected when a rule denies it or its reservation fails, and reserved when the rules allow it and the reservation succeeds.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-249#3
origin:
  kind: import
  ref: design-decisions:D-249#3
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T12:00:00.000Z'
approved_by: author, 2026-12-23
semantic_text: An intent is rejected when a rule denies it or its reservation fails, and reserved when the rules allow it and the reservation succeeds.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 27325f8634acae1e10a638d8dbb1d26bb5a4949097a89a31657fd521f7d7d26f
semantic_inventory:
  - claim_key: CLAIM-66508951AD780F79
    claim_text: An intent is rejected when a rule denies it or its reservation fails, and reserved when the rules allow it and the reservation succeeds
    role: normative
    status: missing
    span:
      start: 0
      end: 135
    subjects:
      - execution.intent_admission
logic_claims:
  - CLAIM-66508951AD780F79
id: REQ-decision-d249-3-intent-rejected-when-denied-or-unreserved
type: req
---
An intent is rejected when a rule denies it or its reservation fails, and reserved when the rules allow it and the reservation succeeds.

## Context

Reason not stated beyond the decision's own text.

## Source

> submitted --> rejected: outside the fief's scope, a rule denies, or the reservation fails; submitted --> reserved: rules allow and the reservation succeeds

docs/DESIGN.md, D-249.