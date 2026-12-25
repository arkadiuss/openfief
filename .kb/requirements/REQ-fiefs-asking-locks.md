---
title: Asking for a reapproval locks the kills before the fief
status: open
firmness: exploratory
tags:
  - fiefs
  - kills
semantic_text: Asking for the approval that makes a suspended fief active again, and taking it, must take the locks of the kills over the fief before the fief's own.
rationale: Every change that gives authority takes them in that order. The other way round, a change under way, a kill and the owner's request waited for each other until PostgreSQL broke the deadlock.
origin:
  kind: agent
  ref: Coordinator session's brief after the security review of the reapproval, 2026-12-25
  recorded_at: '2026-12-25T02:34:06.618Z'
semantic_inventory:
  - claim_key: CLAIM-7612A7B5B124DCF3
    claim_text: Asking for the approval that makes a suspended fief active again, and taking it, must take the locks of the kills over the fief before the fief's own
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 149
    subjects:
      - fiefs.asking_locks
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e8cd278170019475614639247689d5d0b84b4d1427fdf1d07bfa8b4cf80053ea
logic_claims:
  - CLAIM-7612A7B5B124DCF3
id: REQ-fiefs-asking-locks
type: req
---
Asking for the approval that makes a suspended fief active again, and taking it, must take the locks of the kills over the fief before the fief's own.

## Context

Every change that gives authority takes them in that order. The other way round, a change under way, a kill and the owner's request waited for each other until PostgreSQL broke the deadlock.

## Source

> Add EventReapprove there, with the crossing as a test.

Coordinator session's brief after the security review of the reapproval, 2026-12-25; D-245, D-275.