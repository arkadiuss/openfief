---
title: A change that suspends or revokes a fief, or changes its mode, moves or releases its intents not yet routed in the same transaction
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
  - decision:D-249
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23
  recorded_at: '2026-12-23T11:55:49.225Z'
semantic_text: A change that suspends or revokes a fief, or changes its mode, moves or releases its intents not yet routed in the same transaction; such a change tells its caller which orders are still to cancel.
rationale: A caller that could forget the effect would leave authority behind after a kill (D-245) or a lowered mode (D-249).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 0573fb9e58c85b0eb3b815051c850499ecd1243398bc2c6afde32a361dc35067
semantic_inventory:
  - claim_key: CLAIM-CB9F001D53F2DC13
    claim_text: A change that suspends or revokes a fief, or changes its mode, moves or releases its intents not yet routed in the same transaction
    role: descriptive
    status: missing
    span:
      start: 0
      end: 131
    subjects:
      - execution.stop_releases_intents
  - claim_key: CLAIM-31C3DE4163708C41
    claim_text: such a change tells its caller which orders are still to cancel
    role: descriptive
    status: missing
    span:
      start: 133
      end: 196
    subjects:
      - execution.stop_releases_intents
logic_claims:
  - CLAIM-CB9F001D53F2DC13
  - CLAIM-31C3DE4163708C41
id: REQ-execution-stop-releases-intents
type: req
---
A change that suspends or revokes a fief, or changes its mode, moves or releases its intents not yet routed in the same transaction; such a change tells its caller which orders are still to cancel.

## Context

A caller that could forget the effect would leave authority behind after a kill (D-245) or a lowered mode (D-249). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23.