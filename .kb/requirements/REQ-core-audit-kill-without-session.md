---
title: A kill without a valid session is the core's
status: open
firmness: exploratory
tags:
  - audit
  - decision:D-250
semantic_text: A recorded kill that names no valid session of the owner's is entered in the audit log as the core's.
rationale: A kill has to stand whatever its caller sends along. The entry can't name somebody nobody knows.
origin:
  kind: agent
  ref: Coordinator session's brief of small corrections after a review of the order gateway, 2026-12-25
  recorded_at: '2026-12-26T18:24:03.031Z'
semantic_inventory:
  - claim_key: CLAIM-458A1462C798F5AD
    claim_text: A recorded kill that names no valid session of the owner's is entered in the audit log as the core's
    role: descriptive
    status: missing
    span:
      start: 0
      end: 100
    subjects:
      - core.audit_kill_actor
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 44a010f4b021dc504ba553bc59506a0f9f1cc2ffb1acd0410ca7aebbfe7ea2af
logic_claims:
  - CLAIM-458A1462C798F5AD
id: REQ-core-audit-kill-without-session
type: req
---
A recorded kill that names no valid session of the owner's is entered in the audit log as the core's.

## Context

A kill has to stand whatever its caller sends along. The entry can't name somebody nobody knows.

## Source

> **[D-250]** Every intent, policy decision, approval, order, fill, lease change, mode change and kill enters the audit log (D-211) in the same transaction as the change itself, naming its records by ID

docs/DESIGN.md, D-250, with the coordinator session's brief of 2026-12-25.