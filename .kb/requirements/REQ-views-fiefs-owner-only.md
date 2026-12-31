---
title: Only a browser's session, through a view plugin that serves browsers, reads a fief, its orders and its history
status: open
firmness: exploratory
tags:
  - fiefs
  - ui
  - decision:D-55
  - decision:D-137
  - decision:D-297
origin:
  kind: agent
  ref: Author decisions D-297 and D-300 in docs/DESIGN.md, and the coordinator session's brief on who reads a fief, 2026-12-31
  recorded_at: '2026-12-31T20:28:09.827Z'
semantic_text: Only the session of the owner, a viewer or a demo's visitor, through a view plugin that serves browsers, reads a fief, its orders and its history; the read API serves nothing about a fief.
rationale: D-297 names the readers of an account as those of its fiefs. It names no script token and no other plugin, so these get nothing.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: cc5efb305a38cd087881d813549b76e135dcccaec010e11e2838662daa46f000
semantic_inventory:
  - claim_key: CLAIM-24376190F7125F64
    claim_text: Only the session of the owner, a viewer or a demo's visitor, through a view plugin that serves browsers, reads a fief, its orders and its history
    role: descriptive
    status: missing
    span:
      start: 0
      end: 145
    subjects:
      - views.fief_readers
  - claim_key: CLAIM-BC7D4EBD75342824
    claim_text: the read API serves nothing about a fief
    role: descriptive
    status: missing
    span:
      start: 147
      end: 187
    subjects:
      - views.fief_readers
logic_claims:
  - CLAIM-24376190F7125F64
  - CLAIM-BC7D4EBD75342824
id: REQ-views-fiefs-owner-only
type: req
---
Only the session of the owner, a viewer or a demo's visitor, through a view plugin that serves browsers, reads a fief, its orders and its history; the read API serves nothing about a fief.

## Context

What a viewer and a visitor are given is REQ-views-fief-readers. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-297 and D-300 in docs/DESIGN.md, and the coordinator session's brief on who reads a fief, 2026-12-31.