---
title: Only the owner's session, through a view plugin that serves browsers, reads a fief, its orders and its history
status: open
firmness: exploratory
tags:
  - fiefs
  - ui
  - decision:D-55
  - decision:D-137
origin:
  kind: agent
  ref: Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24
  recorded_at: '2026-12-24T19:42:25.009Z'
semantic_text: Only the owner's session, through a view plugin that serves browsers, reads a fief, its orders and its history; the read API serves nothing about a fief.
rationale: No decision on main names another reader, so the option that lets less happen stands until one does.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 78d8f24e7633e6119be2c399aa65a144d28260e6ea4d104391d744918d5794f5
semantic_inventory:
  - claim_key: CLAIM-8B4EC3A8451326BA
    claim_text: Only the owner's session, through a view plugin that serves browsers, reads a fief, its orders and its history
    role: descriptive
    status: missing
    span:
      start: 0
      end: 110
    subjects:
      - views.fief_readers
  - claim_key: CLAIM-BC7D4EBD75342824
    claim_text: the read API serves nothing about a fief
    role: descriptive
    status: missing
    span:
      start: 112
      end: 152
    subjects:
      - views.fief_readers
logic_claims:
  - CLAIM-8B4EC3A8451326BA
  - CLAIM-BC7D4EBD75342824
id: REQ-views-fiefs-owner-only
type: req
---
Only the owner's session, through a view plugin that serves browsers, reads a fief, its orders and its history; the read API serves nothing about a fief.

## Context

No decision on main names another reader, so the option that lets less happen stands until one does. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24.