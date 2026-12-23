---
title: A fief is approved, its lease raised or its shortfall topped up only while the leases of its sleeve's open fiefs stay within the sleeve's cash
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-238
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T16:07:44.404Z'
semantic_text: A fief is approved, its lease raised or its shortfall topped up only while the leases of its sleeve's open fiefs stay within the sleeve's cash.
rationale: The active leases of a sleeve never exceed its cash (D-238), and a top-up takes money from it.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 566ce7e92d5995ce58a11f4a73cbe6016d6678ed6ffc0775673b1f0a8b23ef83
semantic_inventory:
  - claim_key: CLAIM-C9758620AF9AC883
    claim_text: A fief is approved, its lease raised or its shortfall topped up only while the leases of its sleeve's open fiefs stay within the sleeve's cash
    role: descriptive
    status: missing
    span:
      start: 0
      end: 142
    subjects:
      - fiefs.sleeve_cash
logic_claims:
  - CLAIM-C9758620AF9AC883
id: REQ-fiefs-sleeve-cash
type: req
---
A fief is approved, its lease raised or its shortfall topped up only while the leases of its sleeve's open fiefs stay within the sleeve's cash.

## Context

The active leases of a sleeve never exceed its cash (D-238), and a top-up takes money from it. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23.