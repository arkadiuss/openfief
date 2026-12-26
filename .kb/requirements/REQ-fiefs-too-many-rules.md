---
title: Rules that name too much are refused by a rule of their own
status: open
firmness: exploratory
tags:
  - fiefs
  - approvals
semantic_text: When the rule sets of a request do not fit in one approval, the core must refuse the request by a rule of its own, for which the built-in UI says to ask again with fewer instruments.
rationale: An approval holds 64 KiB. A failure without a reason would leave the owner with nothing to do.
origin:
  kind: agent
  ref: Coordinator session's brief to have the approvals of fiefs sign their rule sets, 2026-12-25
  recorded_at: '2026-12-25T06:21:34.850Z'
semantic_inventory:
  - claim_key: CLAIM-A3D5A7056C9340A2
    claim_text: When the rule sets of a request do not fit in one approval, the core must refuse the request by a rule of its own, for which the built-in UI says to ask again with fewer instruments
    role: condition
    status: missing
    span:
      start: 0
      end: 181
    subjects:
      - fiefs.too_many_rules
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a98390de677837cb0f1fcbf4e9ba7fea15d2d326c1bb86f6ed20a89c63eb9401
logic_claims:
  - CLAIM-A3D5A7056C9340A2
id: REQ-fiefs-too-many-rules
type: req
---
When the rule sets of a request do not fit in one approval, the core must refuse the request by a rule of its own, for which the built-in UI says to ask again with fewer instruments.

## Context

An approval holds 64 KiB. A failure without a reason would leave the owner with nothing to do.

## Source

> what each approval must carry, unchanged

Coordinator session's brief to have the approvals of fiefs sign their rule sets, 2026-12-25; D-277.