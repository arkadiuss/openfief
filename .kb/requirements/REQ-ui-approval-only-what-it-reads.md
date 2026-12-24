---
title: The UI approves only what it can put in words
status: open
firmness: exploratory
tags:
  - ui
  - approvals
semantic_text: The built-in UI must offer no way to approve a request that it can't put in words whole, and must still let the owner read its text and deny it.
rationale: A UI older than the core meets kinds and fields it doesn't know. Approving what the page can't explain would be a blind signature; denying changes nothing.
origin:
  kind: agent
  ref: Coordinator session's brief for the approvals page, 2026-12-24
  recorded_at: '2026-12-24T11:50:28.273Z'
semantic_inventory:
  - claim_key: CLAIM-D7AC79A90CE1A1DC
    claim_text: The built-in UI must offer no way to approve a request that it can't put in words whole, and must still let the owner read its text and deny it
    role: normative
    status: missing
    span:
      start: 0
      end: 143
    subjects:
      - ui.unreadable_request
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 071a7b7500a8233c7656e7e852335aa09d6f4717110b78ad1b53be96899f549c
logic_claims:
  - CLAIM-D7AC79A90CE1A1DC
id: REQ-ui-approval-only-what-it-reads
type: req
---
The built-in UI must offer no way to approve a request that it can't put in words whole, and must still let the owner read its text and deny it.

## Context

A UI older than the core meets kinds and fields it doesn't know. Approving what the page can't explain would be a blind signature; denying changes nothing.

## Source

> Kinds register how their content is shown

Coordinator session's brief for the approvals page, 2026-12-24.