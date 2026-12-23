---
title: Every sweep, compounded gain, top-up and lease change of a fief is kept as its own dated row with its amount, and one that moves money with the fief's value before and after it and the resulting peak
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-237
  - decision:D-246
  - decision:D-265
  - decision:D-267
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T11:55:54.149Z'
semantic_text: Every sweep, compounded gain, top-up and lease change of a fief is kept as its own dated row with its amount, and one that moves money with the fief's value before and after it and the resulting peak; every decision on a fief's mode, settings or lease is kept with its approval.
rationale: The drawdown limit's peak follows the fief's flows (P-78, proposed) and a re-approval carries its mode and settings (D-267), so totals and current values alone are not enough.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b3b80114ade20deed191227cba2a84b138219722a69cbc954699764d5e608530
semantic_inventory:
  - claim_key: CLAIM-9D132F71A69D46AE
    claim_text: Every sweep, compounded gain, top-up and lease change of a fief is kept as its own dated row with its amount, and one that moves money with the fief's value before and after it and the resulting peak
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 199
    subjects:
      - fiefs.flows_and_decisions
  - claim_key: CLAIM-D5822ECBED991D3D
    claim_text: every decision on a fief's mode, settings or lease is kept with its approval
    role: descriptive
    status: missing
    span:
      start: 201
      end: 277
    subjects:
      - fiefs.flows_and_decisions
logic_claims:
  - CLAIM-9D132F71A69D46AE
  - CLAIM-D5822ECBED991D3D
id: REQ-fiefs-flows-and-decisions-kept
type: req
---
Every sweep, compounded gain, top-up and lease change of a fief is kept as its own dated row with its amount, and one that moves money with the fief's value before and after it and the resulting peak; every decision on a fief's mode, settings or lease is kept with its approval.

## Context

The drawdown limit's peak follows the fief's flows (P-78, proposed) and a re-approval carries its mode and settings (D-267), so totals and current values alone are not enough. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23.