---
title: A change of the budget ledger and its events are stored together or not at all
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-241
  - decision:D-248
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T11:55:52.477Z'
semantic_text: A change of the budget ledger and its events are stored together or not at all; an intent whose rules, market data or fees cannot be read is refused; a kill and a confirmed cancel need none of them, and a fill needs the fees only when it takes more than its reservation held.
rationale: Every failure fails closed, and exits keep working (D-248).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e7cf04c362ee43ec4bff328eea0932ce3b29564f05e76041021319e4a20ed712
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
  - claim_key: CLAIM-870AD51B28349126
    claim_text: a kill and a confirmed cancel need none of them, and a fill needs the fees only when it takes more than its reservation held
    role: normative
    status: ontology_gap
    span:
      start: 150
      end: 274
    subjects:
      - execution.ledger_fails_closed
logic_claims:
  - CLAIM-492CA9240F7864D4
  - CLAIM-38B8AEE5AACED19D
  - CLAIM-870AD51B28349126
id: REQ-execution-ledger-fails-closed
type: req
---
A change of the budget ledger and its events are stored together or not at all; an intent whose rules, market data or fees cannot be read is refused; a kill and a confirmed cancel need none of them, and a fill needs the fees only when it takes more than its reservation held.

## Context

Every failure fails closed, and exits keep working (D-248). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23.