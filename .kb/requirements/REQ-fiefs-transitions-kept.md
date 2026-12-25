---
title: Every change of a fief's state, suspension or voiding is kept as its own row with its time and its reason, written by the database with the change itself
status: open
firmness: exploratory
tags:
  - fiefs
  - ui
  - decision:D-239
  - decision:D-250
origin:
  kind: agent
  ref: Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24
  recorded_at: '2026-12-24T19:42:31.265Z'
semantic_text: Every change of a fief's state, suspension or voiding is kept as its own row with its time and its reason, written by the database with the change itself; such a row is never changed or deleted.
rationale: The fief's row says only where it is now, and its page shows how it came there.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: acbfea306b37baf12158ecb159fa4e19d4eafa297768c25dcd781792401a4abe
semantic_inventory:
  - claim_key: CLAIM-D03D4CC86A2A4768
    claim_text: Every change of a fief's state, suspension or voiding is kept as its own row with its time and its reason, written by the database with the change itself
    role: descriptive
    status: missing
    span:
      start: 0
      end: 153
    subjects:
      - fiefs.transitions_kept
  - claim_key: CLAIM-BFB08FD81576F121
    claim_text: such a row is never changed or deleted
    role: descriptive
    status: missing
    span:
      start: 155
      end: 193
    subjects:
      - fiefs.transitions_kept
logic_claims:
  - CLAIM-D03D4CC86A2A4768
  - CLAIM-BFB08FD81576F121
id: REQ-fiefs-transitions-kept
type: req
---
Every change of a fief's state, suspension or voiding is kept as its own row with its time and its reason, written by the database with the change itself; such a row is never changed or deleted.

## Context

The fief's row says only where it is now, and its page shows how it came there. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24.