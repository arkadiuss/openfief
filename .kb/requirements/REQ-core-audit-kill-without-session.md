---
title: A kill without a valid session is the core's
status: open
firmness: exploratory
tags:
  - audit
  - decision:D-250
semantic_text: A kill that names no valid session of the owner's is entered in the audit log as the core's, and is never refused for that.
rationale: A kill has to stand whatever its caller sends along. The entry can't name somebody nobody knows.
origin:
  kind: agent
  ref: Coordinator session's brief of small corrections after a review of the order gateway, 2026-12-25
  recorded_at: '2026-12-25T07:48:56.072Z'
semantic_inventory:
  - claim_key: CLAIM-0C1B4AFCDEF5A608
    claim_text: A kill that names no valid session of the owner's is entered in the audit log as the core's, and is never refused for that
    role: descriptive
    status: missing
    span:
      start: 0
      end: 122
    subjects:
      - core.audit_kill_actor
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 79a4e5bee67b36ac13d4db27e264b9dea80750a69596a9a8fbaa5f2734398a10
logic_claims:
  - CLAIM-0C1B4AFCDEF5A608
id: REQ-core-audit-kill-without-session
type: req
---
A kill that names no valid session of the owner's is entered in the audit log as the core's, and is never refused for that.

## Context

A kill has to stand whatever its caller sends along. The entry can't name somebody nobody knows.

## Source

> **[D-250]** Every intent, policy decision, approval, order, fill, lease change, mode change and kill enters the audit log (D-211) in the same transaction as the change itself, naming its records by ID

docs/DESIGN.md, D-250, with the coordinator session's brief of 2026-12-25.