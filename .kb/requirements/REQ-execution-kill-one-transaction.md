---
title: A kill is stored, suspends each active fief in its scope, voids the approval of each one approved and not yet active and releases their agents' intents not yet routed in one transaction
status: closed
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
  - decision:D-248
  - decision:D-275
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T22:05:18.074Z'
semantic_text: A kill is stored, suspends each active fief in its scope, voids the approval of each one approved and not yet active and releases their agents' intents not yet routed in one transaction; a fief whose rows cannot be read holds up none of the others, is named, and keeps the kill from being cleared until the kill is repeated.
rationale: Half a kill would leave an approval that can still be acted on (D-275), and one damaged fief must not keep the others going (D-248).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5f21fb6b78270ea8bce60cd52fa3c2feba539861143879c6735ce2d41dfc7e07
semantic_inventory:
  - claim_key: CLAIM-68C7E7E8A505C868
    claim_text: A kill is stored, suspends each active fief in its scope, voids the approval of each one approved and not yet active and releases their agents' intents not yet routed in one transaction
    role: descriptive
    status: missing
    span:
      start: 0
      end: 185
    subjects:
      - execution.kill_transaction
  - claim_key: CLAIM-527A7C10E2521F87
    claim_text: a fief whose rows cannot be read holds up none of the others, is named, and keeps the kill from being cleared until the kill is repeated
    role: normative
    status: missing
    span:
      start: 187
      end: 323
    subjects:
      - execution.kill_transaction
logic_claims:
  - CLAIM-68C7E7E8A505C868
  - CLAIM-527A7C10E2521F87
id: REQ-execution-kill-one-transaction
type: req
---
A kill is stored, suspends each active fief in its scope, voids the approval of each one approved and not yet active and releases their agents' intents not yet routed in one transaction; a fief whose rows cannot be read holds up none of the others, is named, and keeps the kill from being cleared until the kill is repeated.

## Context

Half a kill would leave an approval that can still be acted on (D-275), and one damaged fief must not keep the others going (D-248). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23.

Superseded: a kill that waited for every fief before it stood could be undone by one stuck row or its caller's deadline.