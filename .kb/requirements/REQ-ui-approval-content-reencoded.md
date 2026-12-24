---
title: A content the words don't hold whole can't be approved
status: open
firmness: exploratory
tags:
  - ui
  - approvals
  - decision:D-244
semantic_text: The built-in UI must encode again what it read of a request's content, for every kind, and must offer no way to approve the request unless that gives the content byte for byte.
rationale: The security review showed that a JSON reader keeps the last of two equal keys and ignores their case, so a content could say one amount and the page show another. The page checks it once for all kinds, and a view can't be made without it.
origin:
  kind: agent
  ref: Coordinator session's brief after the security review of the approvals page, 2026-12-24
  recorded_at: '2026-12-24T12:59:18.210Z'
semantic_inventory:
  - claim_key: CLAIM-041068EC03AE1C97
    claim_text: The built-in UI must encode again what it read of a request's content, for every kind, and must offer no way to approve the request unless that gives the content byte for byte
    role: exception
    status: missing
    span:
      start: 0
      end: 175
    subjects:
      - ui.content_reencoded
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e43d913b348537bb842147e0b81b47e63f36c8d750d0f61d5d2e344dddcdbea8
logic_claims:
  - CLAIM-041068EC03AE1C97
id: REQ-ui-approval-content-reencoded
type: req
---
The built-in UI must encode again what it read of a request's content, for every kind, and must offer no way to approve the request unless that gives the content byte for byte.

## Context

The security review showed that a JSON reader keeps the last of two equal keys and ignores their case, so a content could say one amount and the page show another. The page checks it once for all kinds, and a view can't be made without it.

## Source

> Enforce it once in the page, not per view

Coordinator session's brief, 2026-12-24, after the security review of the approvals page (M1).