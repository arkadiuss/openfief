---
title: The gateway trades a fief on the account stored with it
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-269
  - decision:D-285
origin:
  kind: agent
  ref: Author decisions D-161, D-238, D-244, D-269 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's account, 2026-12-24
  recorded_at: '2026-12-24T08:57:56.391Z'
semantic_text: The gateway trades a fief on the account stored with it; a fief whose account has no trading connection, or that names none, trades on none.
rationale: The owner signed the account (D-285), so the gateway asks nothing else which it is.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f0bfd1bb77ab41694442cb5719eca82d874e8ec63641e0cc624c48b6fe42e229
semantic_inventory:
  - claim_key: CLAIM-A17520852CB6707F
    claim_text: The gateway trades a fief on the account stored with it
    role: descriptive
    status: missing
    span:
      start: 0
      end: 55
    subjects:
      - execution.stored_account
  - claim_key: CLAIM-31D355E6F2F4BEC5
    claim_text: a fief whose account has no trading connection, or that names none, trades on none
    role: descriptive
    status: missing
    span:
      start: 57
      end: 139
    subjects:
      - execution.stored_account
logic_claims:
  - CLAIM-A17520852CB6707F
  - CLAIM-31D355E6F2F4BEC5
id: REQ-execution-gateway-stored-account
type: req
---
The gateway trades a fief on the account stored with it; a fief whose account has no trading connection, or that names none, trades on none.

## Context

The owner signed the account (D-285), so the gateway asks nothing else which it is. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-161, D-238, D-244, D-269 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's account, 2026-12-24.