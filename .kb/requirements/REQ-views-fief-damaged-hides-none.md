---
title: A fief or an order whose record can't be read is listed with its ID and state as unreadable
status: open
firmness: exploratory
tags:
  - fiefs
  - ui
  - decision:D-55
  - decision:D-248
origin:
  kind: agent
  ref: Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24
  recorded_at: '2026-12-24T19:42:29.084Z'
semantic_text: A fief or an order whose record can't be read is listed with its ID and state as unreadable; it hides no other fief, order or entry of a history, and the core logs why without quoting an amount.
rationale: One damaged row must not leave the owner blind to the rest.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c6512fe3df41483602ec2c7231caa893d3cb0f4f60eb63a20dbcc27fbe45b8ac
semantic_inventory:
  - claim_key: CLAIM-B19F49EC823433AC
    claim_text: A fief or an order whose record can't be read is listed with its ID and state as unreadable
    role: normative
    status: missing
    span:
      start: 0
      end: 91
    subjects:
      - views.damaged_fief
  - claim_key: CLAIM-CE223EB7069E9379
    claim_text: it hides no other fief, order or entry of a history, and the core logs why without quoting an amount
    role: descriptive
    status: missing
    span:
      start: 93
      end: 193
    subjects:
      - views.damaged_fief
logic_claims:
  - CLAIM-B19F49EC823433AC
  - CLAIM-CE223EB7069E9379
id: REQ-views-fief-damaged-hides-none
type: req
---
A fief or an order whose record can't be read is listed with its ID and state as unreadable; it hides no other fief, order or entry of a history, and the core logs why without quoting an amount.

## Context

One damaged row must not leave the owner blind to the rest. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24.