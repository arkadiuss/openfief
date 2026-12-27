---
title: The core hands a revoked fief's holdings to the owner once its orders are done
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-239
  - decision:D-250
origin:
  kind: agent
  ref: Author decisions D-239 and D-250 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-27T08:39:02.856Z'
semantic_text: While trading is on the core goes over the revoked fiefs that still hold something every five seconds and hands the holdings of each to the owner; a fief whose order isn't done yet, or that has a fill nobody has answered for, waits without an entry in the log; one that has to wait keeps no other from it.
rationale: A revoked fief's holdings are the owner's, and nobody should have to ask for them once the broker is done with its orders.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 06cb8a963c3179f81042cfe5f44405d8299074d328d512ab0afd8d0ae581daea
semantic_inventory:
  - claim_key: CLAIM-940C7F358A2B95D2
    claim_text: While trading is on the core goes over the revoked fiefs that still hold something every five seconds and hands the holdings of each to the owner
    role: descriptive
    status: missing
    span:
      start: 0
      end: 145
    subjects:
      - core.fief_hand_over
  - claim_key: CLAIM-7D0009BC2163B2DE
    claim_text: a fief whose order isn't done yet, or that has a fill nobody has answered for, waits without an entry in the log
    role: descriptive
    status: missing
    span:
      start: 147
      end: 259
    subjects:
      - core.fief_hand_over
  - claim_key: CLAIM-3A4BC15042C00D6C
    claim_text: one that has to wait keeps no other from it
    role: descriptive
    status: missing
    span:
      start: 261
      end: 304
    subjects:
      - core.fief_hand_over
logic_claims:
  - CLAIM-940C7F358A2B95D2
  - CLAIM-7D0009BC2163B2DE
  - CLAIM-3A4BC15042C00D6C
id: REQ-core-fief-hand-over
type: req
---
While trading is on the core goes over the revoked fiefs that still hold something every five seconds and hands the holdings of each to the owner; a fief whose order isn't done yet, or that has a fill nobody has answered for, waits without an entry in the log; one that has to wait keeps no other from it.

## Context

A revoked fief's holdings are the owner's, and nobody should have to ask for them once the broker is done with its orders. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-239 and D-250 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27.