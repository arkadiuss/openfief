---
title: A fill waits while its fief's account can't be read
status: open
firmness: default
tags:
  - core
  - execution
  - decision:D-291
  - decision:D-247
origin:
  kind: agent
  ref: D-291 and D-247 in section 4 of docs/DESIGN.md, with the review of the owner's fee rule as the coordinator session relayed it, 2026-12-30
  recorded_at: '2026-12-30T16:48:08.779Z'
rationale: The account says whether the fees go by the owner's rule, where a fee past it suspends nothing (D-291), or by the broker's table, where it does (D-247). Booking the fill without knowing suspends a fief wrongly or lets one go on wrongly, and a moment later the account can be read.
semantic_text: While the account of a fief can't be read, a fill of its order must not be booked and nothing of the fief may change; the fill must be booked by the fief's own fees when it is handed in again; a fill of a fief whose rows are gone or corrupt must be kept for the owner like any other that can't be booked.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a211951e828558684b4ae701bfa446d505afdc6131e00e7568d5e1b569a7970e
semantic_inventory:
  - claim_key: CLAIM-837493CB6641FC6F
    claim_text: While the account of a fief can't be read, a fill of its order must not be booked and nothing of the fief may change
    role: normative
    status: missing
    span:
      start: 0
      end: 116
    subjects:
      - execution.fill_waits_for_its_fief
  - claim_key: CLAIM-B701B5A2110B6E38
    claim_text: the fill must be booked by the fief's own fees when it is handed in again
    role: normative
    status: ontology_gap
    span:
      start: 118
      end: 191
    subjects:
      - execution.fill_waits_for_its_fief
  - claim_key: CLAIM-E778EA82F3022412
    claim_text: a fill of a fief whose rows are gone or corrupt must be kept for the owner like any other that can't be booked
    role: normative
    status: missing
    span:
      start: 193
      end: 303
    subjects:
      - execution.fill_waits_for_its_fief
logic_claims:
  - CLAIM-837493CB6641FC6F
  - CLAIM-B701B5A2110B6E38
  - CLAIM-E778EA82F3022412
id: REQ-execution-fill-waits-for-its-fief
type: req
---
While the account of a fief can't be read, a fill of its order must not be booked and nothing of the fief may change; the fill must be booked by the fief's own fees when it is handed in again; a fill of a fief whose rows are gone or corrupt must be kept for the owner like any other that can't be booked.

## Context

Reviewer's finding on the owner's fee rule: a failed read of the account counted as fees that nobody could check.

## Source

D-291 and D-247 in section 4 of docs/DESIGN.md, with the review of the owner's fee rule as the coordinator session relayed it, 2026-12-30.