---
title: A withdrawn intent that is reserved or waiting is released; its routed order is cancelled as soon as the broker has it, and released if the broker never took it; its working order is cancelled.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-283#2
origin:
  kind: import
  ref: design-decisions:D-283#2
  approved_by: author, 2026-12-24
  recorded_at: '2026-12-24T10:29:56.000Z'
approved_by: author, 2026-12-24
semantic_text: A withdrawn intent that is reserved or waiting is released; its routed order is cancelled as soon as the broker has it, and released if the broker never took it; its working order is cancelled.
semantic_inventory:
  - claim_key: CLAIM-DEAC295CEB9C1A37
    claim_text: A withdrawn intent that is reserved or waiting is released
    role: descriptive
    status: missing
    span:
      start: 0
      end: 58
    subjects:
      - execution.withdrawal_outcome
  - claim_key: CLAIM-08C3321CBA5B0402
    claim_text: its routed order is cancelled as soon as the broker has it, and released if the broker never took it
    role: normative
    status: ontology_gap
    span:
      start: 60
      end: 160
    subjects:
      - execution.withdrawal_outcome
  - claim_key: CLAIM-D0A269F7CC864013
    claim_text: its working order is cancelled
    role: descriptive
    status: missing
    span:
      start: 162
      end: 192
    subjects:
      - execution.withdrawal_outcome
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 0983e5b5b39bdc630d8afb96cfe9174bfd37f4bd088e7d13e784651d030ff695
logic_claims:
  - CLAIM-DEAC295CEB9C1A37
  - CLAIM-08C3321CBA5B0402
  - CLAIM-D0A269F7CC864013
id: REQ-decision-d283-2-what-a-withdrawal-does
type: req
---
A withdrawn intent that is reserved or waiting is released; its routed order is cancelled as soon as the broker has it, and released if the broker never took it; its working order is cancelled.

## Context

Reason not stated beyond the decision's own text.

## Source

> A reserved or waiting intent is released. A routed order is cancelled as soon as the broker has it, and released if the broker never took it. A working order is cancelled.

docs/DESIGN.md, D-283.