---
title: A new intent needs a recent good reconciliation
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-248
semantic_text: A new intent is refused while the last completed reconciliation of its fief's account is older than a limit, or found a difference of the fief's that nothing explains; one that failed since doesn't count as completed; a cancel is never refused for it.
rationale: The gateway rejects every new intent while the reconciliation state is unavailable or stale (D-248), and it is stale once the last completed comparison is too old.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, fifth round, after the author approved the wording of D-282, D-286 and D-287, 2026-12-24
  recorded_at: '2026-12-24T08:06:01.625Z'
semantic_inventory:
  - claim_key: CLAIM-5A77BAAF3D7248CB
    claim_text: A new intent is refused while the last completed reconciliation of its fief's account is older than a limit, or found a difference of the fief's that nothing explains
    role: descriptive
    status: missing
    span:
      start: 0
      end: 166
    subjects:
      - execution.fresh_reconciliation
  - claim_key: CLAIM-1174B10F1BEE03F3
    claim_text: one that failed since doesn't count as completed
    role: descriptive
    status: missing
    span:
      start: 168
      end: 216
    subjects:
      - execution.fresh_reconciliation
  - claim_key: CLAIM-F0F17009BD118540
    claim_text: a cancel is never refused for it
    role: descriptive
    status: missing
    span:
      start: 218
      end: 250
    subjects:
      - execution.fresh_reconciliation
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 3bc80999a3756dc26120d58f50365c512cef2a97be35c5ee9ccc968caf908de8
logic_claims:
  - CLAIM-5A77BAAF3D7248CB
  - CLAIM-1174B10F1BEE03F3
  - CLAIM-F0F17009BD118540
id: REQ-execution-needs-fresh-reconciliation
type: req
---
A new intent is refused while the last completed reconciliation of its fief's account is older than a limit, or found a difference of the fief's that nothing explains; one that failed since doesn't count as completed; a cancel is never refused for it.

## Context

The gateway rejects every new intent while the reconciliation state is unavailable or stale (D-248), and it is stale once the last completed comparison is too old.

## Source

> Reconciliation is stale (D-248) once the last completed comparison of a fief's account is more than 15 minutes old.

The author's decision on the gateway's two durations, 2026-12-24, given in the coordinator session's brief.