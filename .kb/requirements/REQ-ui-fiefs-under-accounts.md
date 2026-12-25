---
title: The fiefs are a view of the Accounts place, linked from the accounts once there is a fief
status: open
firmness: exploratory
tags:
  - fiefs
  - ui
  - decision:D-192
  - decision:D-285
origin:
  kind: agent
  ref: Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24
  recorded_at: '2026-12-24T19:42:33.133Z'
semantic_text: The fiefs are a view of the Accounts place, linked from the accounts once there is a fief; with no fief nothing links to them, and the navigation keeps its four places.
rationale: D-192 gives the UI four places, and each fief lives inside one account (D-285).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7b668d48881d5a5d109b2ae1aad1069d6dc8e629162999d15fe170064ed9e532
semantic_inventory:
  - claim_key: CLAIM-F1BF578105EF16EA
    claim_text: The fiefs are a view of the Accounts place, linked from the accounts once there is a fief
    role: descriptive
    status: missing
    span:
      start: 0
      end: 89
    subjects:
      - ui.fiefs_place
  - claim_key: CLAIM-8E796EB4556EE012
    claim_text: with no fief nothing links to them, and the navigation keeps its four places
    role: descriptive
    status: missing
    span:
      start: 91
      end: 167
    subjects:
      - ui.fiefs_place
logic_claims:
  - CLAIM-F1BF578105EF16EA
  - CLAIM-8E796EB4556EE012
id: REQ-ui-fiefs-under-accounts
type: req
---
The fiefs are a view of the Accounts place, linked from the accounts once there is a fief; with no fief nothing links to them, and the navigation keeps its four places.

## Context

D-192 gives the UI four places, and each fief lives inside one account (D-285). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-55, D-137, D-192, D-235 to D-250 and D-285 in docs/DESIGN.md, with the coordinator session's brief on the fiefs' pages, 2026-12-24.