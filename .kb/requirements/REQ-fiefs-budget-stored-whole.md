---
title: A fief's stored budget reads back as it was stored
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-241
  - decision:D-248
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T11:55:44.062Z'
semantic_text: A fief's stored budget reads back as it was stored; one whose parts do not add up refuses every change of its fief.
rationale: The ledger lives in PostgreSQL (D-241) and every failure fails closed (D-248), so damaged figures must not fund an intent.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4cfc79a29693751da5a765cf9f92f14cb197b273e67d485c39487658681593c0
semantic_inventory:
  - claim_key: CLAIM-D5C0058E7BF47FE7
    claim_text: A fief's stored budget reads back as it was stored
    role: descriptive
    status: missing
    span:
      start: 0
      end: 50
    subjects:
      - fiefs.stored_budget
  - claim_key: CLAIM-7A534B940B98A4C4
    claim_text: one whose parts do not add up refuses every change of its fief
    role: descriptive
    status: missing
    span:
      start: 52
      end: 114
    subjects:
      - fiefs.stored_budget
logic_claims:
  - CLAIM-D5C0058E7BF47FE7
  - CLAIM-7A534B940B98A4C4
id: REQ-fiefs-budget-stored-whole
type: req
---
A fief's stored budget reads back as it was stored; one whose parts do not add up refuses every change of its fief.

## Context

The ledger lives in PostgreSQL (D-241) and every failure fails closed (D-248), so damaged figures must not fund an intent. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23.