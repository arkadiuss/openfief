---
title: Every sweep, compounded gain, top-up and lease change of a fief is kept as its own dated row with its amount, and one that moves money gets the fief's value before and after it and the resulting peak, once
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-237
  - decision:D-246
  - decision:D-247
  - decision:D-265
  - decision:D-267
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T13:16:58.978Z'
semantic_text: Every sweep, compounded gain, top-up and lease change of a fief is kept as its own dated row with its amount, and one that moves money gets the fief's value before and after it and the resulting peak, once; a fill's sweep is kept before it is valued, and until it is, a change that needs the fief's peak is refused; every decision on a fief's mode, settings or lease is kept with its approval.
rationale: The drawdown limit's peak follows the fief's flows (P-78, a proposal) and is never reset (D-267), a fill is always booked (D-247), and a re-approval carries its mode and settings, so totals and current values alone are not enough.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7948c0d5d5a78de2e32c6beea8a34a6c011648717a40e0633f9016477e59e7a6
semantic_inventory:
  - claim_key: CLAIM-577237829BF8E837
    claim_text: Every sweep, compounded gain, top-up and lease change of a fief is kept as its own dated row with its amount, and one that moves money gets the fief's value before and after it and the resulting peak, once
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 205
    subjects:
      - fiefs.flows_and_decisions
  - claim_key: CLAIM-A5590EF37AC751EB
    claim_text: a fill's sweep is kept before it is valued, and until it is, a change that needs the fief's peak is refused
    role: normative
    status: ontology_gap
    span:
      start: 207
      end: 314
    subjects:
      - fiefs.flows_and_decisions
  - claim_key: CLAIM-D5822ECBED991D3D
    claim_text: every decision on a fief's mode, settings or lease is kept with its approval
    role: descriptive
    status: missing
    span:
      start: 316
      end: 392
    subjects:
      - fiefs.flows_and_decisions
logic_claims:
  - CLAIM-577237829BF8E837
  - CLAIM-A5590EF37AC751EB
  - CLAIM-D5822ECBED991D3D
id: REQ-fiefs-flows-and-decisions-kept
type: req
---
Every sweep, compounded gain, top-up and lease change of a fief is kept as its own dated row with its amount, and one that moves money gets the fief's value before and after it and the resulting peak, once; a fill's sweep is kept before it is valued, and until it is, a change that needs the fief's peak is refused; every decision on a fief's mode, settings or lease is kept with its approval.

## Context

The drawdown limit's peak follows the fief's flows (P-78, a proposal) and is never reset (D-267), a fill is always booked (D-247), and a re-approval carries its mode and settings, so totals and current values alone are not enough. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23.