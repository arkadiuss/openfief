---
title: A fief is approved, or its lease raised, only while the leases of its sleeve's open fiefs stay within the sleeve's cash
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-238
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T11:55:47.512Z'
semantic_text: A fief is approved, or its lease raised, only while the leases of its sleeve's open fiefs stay within the sleeve's cash.
rationale: The active leases of a sleeve never exceed its cash (D-238).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6316893e4ec41d94e3db2e72b709e0901c0a2fc6f1ad13dfca794482f2b65d24
semantic_inventory:
  - claim_key: CLAIM-80CBC48A30999B1D
    claim_text: A fief is approved, or its lease raised, only while the leases of its sleeve's open fiefs stay within the sleeve's cash
    role: descriptive
    status: missing
    span:
      start: 0
      end: 119
    subjects:
      - fiefs.sleeve_cash
logic_claims:
  - CLAIM-80CBC48A30999B1D
id: REQ-fiefs-sleeve-cash
type: req
---
A fief is approved, or its lease raised, only while the leases of its sleeve's open fiefs stay within the sleeve's cash.

## Context

The active leases of a sleeve never exceed its cash (D-238). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23.