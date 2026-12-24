---
title: A subject has a bounded number of approval requests in an hour
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
semantic_text: The core must refuse a new approval request for a subject that had as many requests of that kind in the last hour as the kind's rules let it.
rationale: The second security review of approvals (2026-12-24) found that a request that supersedes another passed the bound of pending ones, so a context that asks without end made the table grow without limit. The default of 20 is the agent's.
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T04:41:02.878Z'
semantic_inventory:
  - claim_key: CLAIM-5F3D532BA81E3854
    claim_text: The core must refuse a new approval request for a subject that had as many requests of that kind in the last hour as the kind's rules let it
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 140
    subjects:
      - approval.subject_rate
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 015286d5235b94f7f7cb87d3f2f1a106da3d5c2dd1828a9e0b24b3703cdaae02
logic_claims:
  - CLAIM-5F3D532BA81E3854
id: REQ-identity-approval-subject-rate
type: req
---
The core must refuse a new approval request for a subject that had as many requests of that kind in the last hour as the kind's rules let it.

## Context

The second security review of approvals (2026-12-24) found that a request that supersedes another passed the bound of pending ones, so a context that asks without end made the table grow without limit. The default of 20 is the agent's.

## Source

> Commit 3: 4 to 10, each as small as it can be.

Coordinator session's brief, 2026-12-24, after the second security review (finding 4: limit the rate per kind and subject).