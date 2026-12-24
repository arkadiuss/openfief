---
title: A change that suspends or revokes a fief, or changes its mode, moves or releases its intents not yet routed in the same transaction
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
  - decision:D-247
  - decision:D-248
  - decision:D-249
origin:
  kind: agent
  ref: Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23
  recorded_at: '2026-12-23T23:32:30.796Z'
semantic_text: A change that suspends or revokes a fief, or changes its mode, moves or releases its intents not yet routed in the same transaction; a change that suspends or revokes a fief tells its caller which orders are still to cancel, also of a fief whose rows cannot be read, and says which it could not list; damage to an intent or to its fief keeps no fief from being suspended and hides no breach, and an intent it could not release is told and released once it is repaired.
rationale: A caller that could forget the effect would leave authority behind after a kill (D-245) or a lowered mode (D-249), an order the kill doesn't name would stay live at the broker, and damage must not keep a fief going (D-248).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 20456da5801619e62ce79e6bcf47e63be74e70eec8be91825fa008a95abe90ad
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
  - claim_key: CLAIM-151E920CD7D94427
    claim_text: a change that suspends or revokes a fief tells its caller which orders are still to cancel, also of a fief whose rows cannot be read, and says which it could not list
    role: normative
    status: ontology_gap
    span:
      start: 133
      end: 299
    subjects:
      - execution.stop_releases_intents
  - claim_key: CLAIM-31F09701A1CCE0E8
    claim_text: damage to an intent or to its fief keeps no fief from being suspended and hides no breach, and an intent it could not release is told and released once it is repaired
    role: descriptive
    status: missing
    span:
      start: 301
      end: 467
    subjects:
      - execution.stop_releases_intents
logic_claims:
  - CLAIM-CB9F001D53F2DC13
  - CLAIM-151E920CD7D94427
  - CLAIM-31F09701A1CCE0E8
id: REQ-execution-stop-releases-intents
type: req
---
A change that suspends or revokes a fief, or changes its mode, moves or releases its intents not yet routed in the same transaction; a change that suspends or revokes a fief tells its caller which orders are still to cancel, also of a fief whose rows cannot be read, and says which it could not list; damage to an intent or to its fief keeps no fief from being suspended and hides no breach, and an intent it could not release is told and released once it is repaired.

## Context

A caller that could forget the effect would leave authority behind after a kill (D-245) or a lowered mode (D-249), an order the kill doesn't name would stay live at the broker, and damage must not keep a fief going (D-248). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-233, D-238, D-241, D-242, D-245, D-247 to D-249 and D-275 to D-278 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the budget ledger, 2026-12-23.