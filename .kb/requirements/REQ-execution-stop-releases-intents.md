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
  recorded_at: '2026-12-23T18:06:28.914Z'
semantic_text: A change that suspends or revokes a fief, or changes its mode, moves or releases its intents not yet routed in the same transaction; a change that suspends or revokes a fief tells its caller which orders are still to cancel; a kill tells them also of a fief whose rows cannot be read, and says which it could not list.
rationale: A caller that could forget the effect would leave authority behind after a kill (D-245) or a lowered mode (D-249), and an order the kill doesn't name would stay live at the broker.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: fa0a1849873c32cca7c69f4e5ea0750e90521b5ece765b9019823bd2f405dea1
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
  - claim_key: CLAIM-00BFB7830A8C1A5B
    claim_text: a change that suspends or revokes a fief tells its caller which orders are still to cancel
    role: descriptive
    status: missing
    span:
      start: 133
      end: 223
    subjects:
      - execution.stop_releases_intents
  - claim_key: CLAIM-33D96173154555EC
    claim_text: a kill tells them also of a fief whose rows cannot be read, and says which it could not list
    role: normative
    status: missing
    span:
      start: 225
      end: 317
    subjects:
      - execution.stop_releases_intents
logic_claims:
  - CLAIM-CB9F001D53F2DC13
  - CLAIM-00BFB7830A8C1A5B
  - CLAIM-33D96173154555EC
id: REQ-execution-stop-releases-intents
type: req
---
A change that suspends or revokes a fief, or changes its mode, moves or releases its intents not yet routed in the same transaction; a change that suspends or revokes a fief tells its caller which orders are still to cancel; a kill tells them also of a fief whose rows cannot be read, and says which it could not list.

## Context

A caller that could forget the effect would leave authority behind after a kill (D-245) or a lowered mode (D-249), and an order the kill doesn't name would stay live at the broker. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-245 and D-247 to D-249 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the budget ledger in PostgreSQL, 2026-12-23.