---
title: A new intent needs a recent good reconciliation
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-248
semantic_text: A new intent is refused while the last completed reconciliation of its fief's account is older than a limit, or found a difference of the fief's that nothing explains, or one that has been there for longer than something on its way may take; one that failed since doesn't count as completed; a cancel is never refused for it.
rationale: The gateway rejects every new intent while the reconciliation state is unavailable or stale (D-248), and it is stale once the last completed comparison is too old.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, sixth round, after the fifth review and D-293, 2026-12-24
  recorded_at: '2026-12-24T09:28:46.408Z'
semantic_inventory:
  - claim_key: CLAIM-C309A01FEA35BA58
    claim_text: A new intent is refused while the last completed reconciliation of its fief's account is older than a limit, or found a difference of the fief's that nothing explains, or one that has been there for longer than something on its way may take
    role: descriptive
    status: missing
    span:
      start: 0
      end: 240
    subjects:
      - execution.fresh_reconciliation
  - claim_key: CLAIM-1174B10F1BEE03F3
    claim_text: one that failed since doesn't count as completed
    role: descriptive
    status: missing
    span:
      start: 242
      end: 290
    subjects:
      - execution.fresh_reconciliation
  - claim_key: CLAIM-F0F17009BD118540
    claim_text: a cancel is never refused for it
    role: descriptive
    status: missing
    span:
      start: 292
      end: 324
    subjects:
      - execution.fresh_reconciliation
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 43d7d5a56dfb978c4d2e87b7b46833b2902eca81266078b9fde756d207aec4e4
logic_claims:
  - CLAIM-C309A01FEA35BA58
  - CLAIM-1174B10F1BEE03F3
  - CLAIM-F0F17009BD118540
id: REQ-execution-needs-fresh-reconciliation
type: req
---
A new intent is refused while the last completed reconciliation of its fief's account is older than a limit, or found a difference of the fief's that nothing explains, or one that has been there for longer than something on its way may take; one that failed since doesn't count as completed; a cancel is never refused for it.

## Context

The gateway rejects every new intent while the reconciliation state is unavailable or stale (D-248), and it is stale once the last completed comparison is too old.

## Source

> Reconciliation is stale (D-248) once the last completed comparison of a fief's account is more than 15 minutes old.

The author's decision on the gateway's two durations, 2026-12-24, given in the coordinator session's brief.