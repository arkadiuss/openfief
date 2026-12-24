---
title: An intent's reservation is one conditional update of its fief, in the transaction that stores the intent and the rules' decision on it
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-233
  - decision:D-241
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T11:55:45.849Z'
semantic_text: An intent's reservation is one conditional update of its fief, in the transaction that stores the intent and the rules' decision on it; concurrent intents never reserve more than the lease or the same units twice.
rationale: GR-6 has to hold when intents arrive at once, which D-233's first criterion tests.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6cad9c26e968a66532b68fc4a58527011090491cf24ad202b9aa0cd89e26460a
semantic_inventory:
  - claim_key: CLAIM-B6C04DE41D8D87A8
    claim_text: An intent's reservation is one conditional update of its fief, in the transaction that stores the intent and the rules' decision on it
    role: descriptive
    status: missing
    span:
      start: 0
      end: 134
    subjects:
      - fiefs.reservation_atomic
  - claim_key: CLAIM-035420B659655C0B
    claim_text: concurrent intents never reserve more than the lease or the same units twice
    role: descriptive
    status: missing
    span:
      start: 136
      end: 212
    subjects:
      - fiefs.reservation_atomic
logic_claims:
  - CLAIM-B6C04DE41D8D87A8
  - CLAIM-035420B659655C0B
id: REQ-fiefs-reservation-atomic
type: req
---
An intent's reservation is one conditional update of its fief, in the transaction that stores the intent and the rules' decision on it; concurrent intents never reserve more than the lease or the same units twice.

## Context

GR-6 has to hold when intents arrive at once, which D-233's first criterion tests. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23.