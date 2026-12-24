---
title: Requests that wait are part of the Inbox
status: open
firmness: exploratory
tags:
  - ui
  - approvals
  - decision:D-192
semantic_text: The built-in UI must gather the approval requests that wait for the owner in the Inbox, count them with its open items, and never say there that nothing needs the owner while one waits.
rationale: D-192 gives the UI four places and gathers what needs the owner in the Inbox, so approvals get no place of their own in the navigation. That a request counts like an item is the agent's reading.
origin:
  kind: agent
  ref: Coordinator session's brief for the approvals page, 2026-12-24
  recorded_at: '2026-12-24T11:50:14.685Z'
semantic_inventory:
  - claim_key: CLAIM-F6C18CE398F53FA8
    claim_text: The built-in UI must gather the approval requests that wait for the owner in the Inbox, count them with its open items, and never say there that nothing needs the owner while one waits
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 184
    subjects:
      - ui.waiting_requests_place
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6a33025ac6f6203ee98408055da52d647b44584bcc77102c5dc07d9cdf4d67e5
logic_claims:
  - CLAIM-F6C18CE398F53FA8
id: REQ-ui-approvals-in-inbox
type: req
---
The built-in UI must gather the approval requests that wait for the owner in the Inbox, count them with its open items, and never say there that nothing needs the owner while one waits.

## Context

D-192 gives the UI four places and gathers what needs the owner in the Inbox, so approvals get no place of their own in the navigation. That a request counts like an item is the agent's reading.

## Source

> what needs the owner gathers in the Inbox

OpenFief author decisions (docs/DESIGN.md), D-192. Coordinator session's brief for the approvals page, 2026-12-24.