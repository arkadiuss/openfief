---
title: The core writes the audit chain's head to its log once a day, once for all replicas
status: open
firmness: exploratory
tags:
  - audit
  - proposal:P-83
semantic_text: Once in each UTC day the core must write the audit chain's head, the newest entry's ID and hash and nothing else of the entry, to its own log, one line however many replicas run or restart.
rationale: Whoever can rewrite the audit log's table can make every hash again (D-250), but not a line that already left with the core's log. P-83 is a proposal the author has not decided. The UTC day, the time and the job are the agent's choices.
origin:
  kind: agent
  ref: Proposal P-83 in docs/proposals/ (commit 1801253c, not decided), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T16:30:20.649Z'
semantic_inventory:
  - claim_key: CLAIM-DA2FCC1960C1B0C5
    claim_text: Once in each UTC day the core must write the audit chain's head, the newest entry's ID and hash and nothing else of the entry, to its own log, one line however many replicas run or restart
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 188
    subjects:
      - audit.head_daily_line
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c31c3d415fdfa611659ef0a6ec95f913284620179aba30f8e220239b45cced37
logic_claims:
  - CLAIM-DA2FCC1960C1B0C5
id: REQ-core-audit-head-daily
type: req
---
Once in each UTC day the core must write the audit chain's head, the newest entry's ID and hash and nothing else of the entry, to its own log, one line however many replicas run or restart.

## Context

Whoever can rewrite the audit log's table can make every hash again (D-250), but not a line that already left with the core's log. P-83 is a proposal the author has not decided. The UTC day, the time and the job are the agent's choices.

## Source

> So the chain's latest hash also leaves the database: the audit page shows it, the verify command prints it, and the core writes it to its log once a day.

P-83, docs/proposals/control-plane.md, not decided.