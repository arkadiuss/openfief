---
title: A core that doesn't serve orders placed by hand gives no fief manual mode
status: open
firmness: default
tags:
  - control-plane
  - decision:D-291
  - decision:D-269
origin:
  kind: agent
  ref: D-291 and D-269 of docs/DESIGN.md, with the coordinator session's brief of 2026-12-30 to refuse manual mode where the core doesn't serve it
  recorded_at: '2026-12-30T13:17:44.758Z'
rationale: Without the marking and the import's match (D-291) an agent's orders would hold the lease of a manual fief and end unfilled.
semantic_text: 'In a core that doesn''t serve the orders an owner places by hand, no fief gets manual mode: its account isn''t told, and its approval, a change of its mode and its becoming active again in it are refused by the rule manual_mode and change nothing; a fief in manual mode already keeps it and can leave it.'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 65c30be40b4129fae639114b984a3d54795af475f2454c2ca351632c2d2ff8aa
semantic_inventory:
  - claim_key: CLAIM-A54E787F1EF40D3E
    claim_text: 'In a core that doesn''t serve the orders an owner places by hand, no fief gets manual mode: its account isn''t told, and its approval, a change of its mode and its becoming active again in it are refused by the rule manual_mode and change nothing'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 244
    subjects:
      - fiefs.manual_mode_served
  - claim_key: CLAIM-53C534F4F638D915
    claim_text: a fief in manual mode already keeps it and can leave it
    role: descriptive
    status: missing
    span:
      start: 246
      end: 301
    subjects:
      - fiefs.manual_mode_served
logic_claims:
  - CLAIM-A54E787F1EF40D3E
  - CLAIM-53C534F4F638D915
id: REQ-fiefs-manual-mode-served
type: req
---
In a core that doesn't serve the orders an owner places by hand, no fief gets manual mode: its account isn't told, and its approval, a change of its mode and its becoming active again in it are refused by the rule manual_mode and change nothing; a fief in manual mode already keeps it and can leave it.

## Context

Only the tests have manual mode served today.

## Source

D-291 and D-269 of docs/DESIGN.md, with the coordinator session's brief of 2026-12-30 to refuse manual mode where the core doesn't serve it.