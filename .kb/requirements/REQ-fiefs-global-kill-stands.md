---
title: While a global kill stands, no fief becomes active, no intent is reserved and no agent's intent is routed
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
  - decision:D-248
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T12:36:58.058Z'
semantic_text: While a global kill stands, no fief becomes active, no intent is reserved and no agent's intent is routed; a fief that becomes active at the same moment as a global kill is refused or suspended by it; only the owner's approval clears it, once no fief is active, and clearing makes no fief active.
rationale: A kill suspends every fief in its scope (D-245), which a fief activated at that moment would otherwise escape.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7e116ad108f662a1e3f17fa4e7d093f0c91e236d58ad0b39b1ebbaecd9e912e3
semantic_inventory:
  - claim_key: CLAIM-A06A243C1E872576
    claim_text: While a global kill stands, no fief becomes active, no intent is reserved and no agent's intent is routed
    role: descriptive
    status: missing
    span:
      start: 0
      end: 105
    subjects:
      - fiefs.global_kill
  - claim_key: CLAIM-4AACB2EB77624BB3
    claim_text: a fief that becomes active at the same moment as a global kill is refused or suspended by it
    role: descriptive
    status: missing
    span:
      start: 107
      end: 199
    subjects:
      - fiefs.global_kill
  - claim_key: CLAIM-6E5E24B984785BFD
    claim_text: only the owner's approval clears it, once no fief is active, and clearing makes no fief active
    role: descriptive
    status: missing
    span:
      start: 201
      end: 295
    subjects:
      - fiefs.global_kill
logic_claims:
  - CLAIM-A06A243C1E872576
  - CLAIM-4AACB2EB77624BB3
  - CLAIM-6E5E24B984785BFD
id: REQ-fiefs-global-kill-stands
type: req
---
While a global kill stands, no fief becomes active, no intent is reserved and no agent's intent is routed; a fief that becomes active at the same moment as a global kill is refused or suspended by it; only the owner's approval clears it, once no fief is active, and clearing makes no fief active.

## Context

A kill suspends every fief in its scope (D-245), which a fief activated at that moment would otherwise escape. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23.