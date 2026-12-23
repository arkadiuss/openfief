---
title: A change of the budget ledger and its events are stored together or not at all
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-241
  - decision:D-247
  - decision:D-248
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T15:44:06.467Z'
semantic_text: A change of the budget ledger and its events are stored together or not at all; an intent whose rules, market data or fees cannot be read is refused; a kill, a confirmed cancel and a fill need none of them.
rationale: Every failure fails closed, and exits keep working (D-248), and a fill is always booked (D-247).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6acfa244bc033c9128373bbfeff0e4c05741e8f2c30080e4519c31b60b92b853
semantic_inventory:
  - claim_key: CLAIM-492CA9240F7864D4
    claim_text: A change of the budget ledger and its events are stored together or not at all
    role: descriptive
    status: missing
    span:
      start: 0
      end: 78
    subjects:
      - execution.ledger_fails_closed
  - claim_key: CLAIM-38B8AEE5AACED19D
    claim_text: an intent whose rules, market data or fees cannot be read is refused
    role: normative
    status: ontology_gap
    span:
      start: 80
      end: 148
    subjects:
      - execution.ledger_fails_closed
  - claim_key: CLAIM-678D3C17D2F2CA5A
    claim_text: a kill, a confirmed cancel and a fill need none of them
    role: descriptive
    status: missing
    span:
      start: 150
      end: 205
    subjects:
      - execution.ledger_fails_closed
logic_claims:
  - CLAIM-492CA9240F7864D4
  - CLAIM-38B8AEE5AACED19D
  - CLAIM-678D3C17D2F2CA5A
id: REQ-execution-ledger-fails-closed
type: req
---
A change of the budget ledger and its events are stored together or not at all; an intent whose rules, market data or fees cannot be read is refused; a kill, a confirmed cancel and a fill need none of them.

## Context

Every failure fails closed, and exits keep working (D-248), and a fill is always booked (D-247). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23.