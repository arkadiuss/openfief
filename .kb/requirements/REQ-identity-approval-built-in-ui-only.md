---
title: The core serves approvals to the built-in UI alone
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
semantic_text: The core must serve the ApprovalService only to the plugin that serves browsers, and to no other view plugin, connector, agent or script token.
rationale: D-244 puts approvals in the built-in UI. The plugin is told apart by its grant's browser path, as for the Ask box's door (D-203), so a second plugin whose browser path the owner approved would pass too.
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T18:36:07.278Z'
semantic_inventory:
  - claim_key: CLAIM-08C72FA114A9BB84
    claim_text: The core must serve the ApprovalService only to the plugin that serves browsers, and to no other view plugin, connector, agent or script token
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 142
    subjects:
      - approval.service_callers
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 58d85f0621b8137e7d0c8e2acd76f3f50358eb1fd1bc136d94b143796fb136d3
logic_claims:
  - CLAIM-08C72FA114A9BB84
id: REQ-identity-approval-built-in-ui-only
type: req
---
The core must serve the ApprovalService only to the plugin that serves browsers, and to no other view plugin, connector, agent or script token.

## Context

D-244 puts approvals in the built-in UI. The plugin is told apart by its grant's browser path, as for the Ask box's door (D-203), so a second plugin whose browser path the owner approved would pass too.

## Source

> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change.

D-244, docs/DESIGN.md.