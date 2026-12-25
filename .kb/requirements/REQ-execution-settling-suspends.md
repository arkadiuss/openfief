---
title: Settling on the owner's word suspends the fief in the same step
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-292
semantic_text: An order is settled on the owner's word only in a transaction that leaves its fief suspended.
rationale: The suspension after a comparison may fail, or the core may die before it. The money would then be free with no approval that names the owner's word.
origin:
  kind: agent
  ref: Coordinator session's brief to fix four findings of a review of the order gateway on accounts kept for agents (F1 to F4), under decisions D-279, D-281 and D-292, docs/DESIGN.md at f398d0ac, 2026-12-24
  recorded_at: '2026-12-24T17:07:39.225Z'
semantic_inventory:
  - claim_key: CLAIM-072463E2FB7CD9A8
    claim_text: An order is settled on the owner's word only in a transaction that leaves its fief suspended
    role: descriptive
    status: missing
    span:
      start: 0
      end: 92
    subjects:
      - execution.settling-suspends
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 324632b031b87f730d6210a0ed6c0727e26f4cc965a0b87970d21417ffa4e45e
logic_claims:
  - CLAIM-072463E2FB7CD9A8
id: REQ-execution-settling-suspends
type: req
---
An order is settled on the owner's word only in a transaction that leaves its fief suspended.

## Context

The suspension after a comparison may fail, or the core may die before it. The money would then be free with no approval that names the owner's word.

## Source

> **[D-292]** Settling needs an owner session and no passkey: the fief stays suspended, and the money can be spent again only after the owner's re-approval (D-239), which is signed and names the order settled this way.

Author decision D-292 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review's findings, 2026-12-24.