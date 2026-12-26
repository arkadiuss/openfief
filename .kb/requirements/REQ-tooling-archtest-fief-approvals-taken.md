---
title: No approval about a fief is used before the fief is held
status: open
firmness: exploratory
tags:
  - tooling
  - approvals
semantic_text: An architecture test must fail for any file outside tests that imports the fiefs or the execution context and names Approvals.Use.
rationale: Use holds the approval first and runs the change after, while every change of a fief holds the fief first and the approval last, so the two could wait for each other. A taker uses the approval up last.
origin:
  kind: agent
  ref: Coordinator session's brief to join the approvals to the fiefs, 2026-12-25
  recorded_at: '2026-12-25T12:58:48.483Z'
semantic_inventory:
  - claim_key: CLAIM-8AE37547CDCCDDC1
    claim_text: An architecture test must fail for any file outside tests that imports the fiefs or the execution context and names Approvals.Use
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 129
    subjects:
      - tooling.fief_approvals_taken
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 9564a1c8f23ee0d1d354a27f5fd76dc099dfeabc743952235a1115c35c2fd34c
logic_claims:
  - CLAIM-8AE37547CDCCDDC1
id: REQ-tooling-archtest-fief-approvals-taken
type: req
---
An architecture test must fail for any file outside tests that imports the fiefs or the execution context and names Approvals.Use.

## Context

Use holds the approval first and runs the change after, while every change of a fief holds the fief first and the approval last, so the two could wait for each other. A taker uses the approval up last.

## Source

> Nothing about a fief uses Approvals.Use, since it takes the locks the other way round; an architecture test says so.

Coordinator session's brief to join the approvals to the fiefs, 2026-12-25.