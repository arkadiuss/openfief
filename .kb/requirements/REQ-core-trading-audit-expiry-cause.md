---
title: The entry of an expired intent says that it expired
status: open
firmness: exploratory
tags:
  - control-plane
  - audit
  - decision:D-250
semantic_text: The audit entry of an intent released at its expiry or at the end of its fief's scope has the cause expire.
rationale: The core releases intents for other causes too, and the entry would otherwise look the same.
origin:
  kind: agent
  ref: Coordinator session's review of the trading audit, 2026-12-25
  recorded_at: '2026-12-26T01:25:11.122Z'
semantic_inventory:
  - claim_key: CLAIM-37E23215AD2C10F8
    claim_text: The audit entry of an intent released at its expiry or at the end of its fief's scope has the cause expire
    role: descriptive
    status: missing
    span:
      start: 0
      end: 106
    subjects:
      - core.expired_intent_entry
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 24374e1f8078f99c771406ad77e35bbf7f906cbcea0a18d46c5c67bde5782e8a
logic_claims:
  - CLAIM-37E23215AD2C10F8
id: REQ-core-trading-audit-expiry-cause
type: req
---
The audit entry of an intent released at its expiry or at the end of its fief's scope has the cause expire.

## Context

The core releases intents for other causes too, and the entry would otherwise look the same.

## Source

> **[D-250]** Every intent, policy decision, approval, order, fill, lease change, mode change and kill enters the audit log (D-211) in the same transaction as the change itself

docs/DESIGN.md, D-250, with the coordinator session's review of 2026-12-25.