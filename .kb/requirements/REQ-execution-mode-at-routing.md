---
title: A fief's mode is read when an intent would route, and a lowered mode takes effect at once on every intent not yet routed
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-235
  - decision:D-239
  - proposal:P-75
semantic_text: An intent does not carry its fief's mode; every step of an agent's intent towards an order takes the intent's own fief as it is now, reads its mode, and is refused unless that fief is active; lowering the mode to approve_each or manual sends a reserved intent to the owner, and lowering it to draft_only releases reserved and awaiting intents with their reservations; raising it moves no intent, so one awaiting the owner stays there until they decide or it expires; no mode change touches a routed intent, its order or a sell-all's intent; a move out of manual, up or down, is refused while any of the fief's intents awaits the owner; a lowering or a move out of manual that leaves out the intent of an open reservation is refused.
rationale: Reason not stated beyond the decisions' own text
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:21.116Z'
semantic_inventory:
  - claim_key: CLAIM-6A9CEB79DF218902
    claim_text: An intent does not carry its fief's mode
    role: descriptive
    status: missing
    span:
      start: 0
      end: 40
    subjects:
      - execution.mode_at_routing
  - claim_key: CLAIM-4A37CF4C696F92C8
    claim_text: every step of an agent's intent towards an order takes the intent's own fief as it is now, reads its mode, and is refused unless that fief is active
    role: exception
    status: ontology_gap
    span:
      start: 42
      end: 190
    subjects:
      - execution.mode_at_routing
  - claim_key: CLAIM-F306F0AD02BB75C6
    claim_text: lowering the mode to approve_each or manual sends a reserved intent to the owner, and lowering it to draft_only releases reserved and awaiting intents with their reservations
    role: descriptive
    status: missing
    span:
      start: 192
      end: 366
    subjects:
      - execution.mode_at_routing
  - claim_key: CLAIM-BA9F69F4B58799B1
    claim_text: raising it moves no intent, so one awaiting the owner stays there until they decide or it expires
    role: descriptive
    status: missing
    span:
      start: 368
      end: 465
    subjects:
      - execution.mode_at_routing
  - claim_key: CLAIM-F48B557B0361FAB8
    claim_text: no mode change touches a routed intent, its order or a sell-all's intent
    role: descriptive
    status: missing
    span:
      start: 467
      end: 539
    subjects:
      - execution.mode_at_routing
  - claim_key: CLAIM-594DC583FD7FADE6
    claim_text: a move out of manual, up or down, is refused while any of the fief's intents awaits the owner
    role: descriptive
    status: missing
    span:
      start: 541
      end: 634
    subjects:
      - execution.mode_at_routing
  - claim_key: CLAIM-34F58786E8014148
    claim_text: a lowering or a move out of manual that leaves out the intent of an open reservation is refused
    role: descriptive
    status: missing
    span:
      start: 636
      end: 731
    subjects:
      - execution.mode_at_routing
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 1470b5f3a7ac43a4062653f84e55abc8897943b3fa0ab8b9513bfff70488ac02
logic_claims:
  - CLAIM-6A9CEB79DF218902
  - CLAIM-4A37CF4C696F92C8
  - CLAIM-F306F0AD02BB75C6
  - CLAIM-BA9F69F4B58799B1
  - CLAIM-F48B557B0361FAB8
  - CLAIM-594DC583FD7FADE6
  - CLAIM-34F58786E8014148
id: REQ-execution-mode-at-routing
type: req
---
An intent does not carry its fief's mode; every step of an agent's intent towards an order takes the intent's own fief as it is now, reads its mode, and is refused unless that fief is active; lowering the mode to approve_each or manual sends a reserved intent to the owner, and lowering it to draft_only releases reserved and awaiting intents with their reservations; raising it moves no intent, so one awaiting the owner stays there until they decide or it expires; no mode change touches a routed intent, its order or a sell-all's intent; a move out of manual, up or down, is refused while any of the fief's intents awaits the owner; a lowering or a move out of manual that leaves out the intent of an open reservation is refused.

## Context

Reason not stated beyond the texts quoted below.

## Source

> Every fief has a mode, which the owner sets.
>
> A fief's lifecycle:
>
> A mode change and intents already open. The gateway reads the fief's mode when it would route an intent, so an intent doesn't carry the mode it was sent under (D-235). Lowering applies at once to every intent not yet routed: to approve-each, a reserved intent waits for the owner; to draft-only, reserved and waiting intents are released. It doesn't touch orders already routed, which a kill stops. Raising never upgrades an intent already waiting. The account decides which modes a fief can have: manual only without a trading connection, approve-each and autotrade only with one. When an account gains a connection, the move out of manual is refused while any intent still waits, since only the owner knows which of them were placed by hand. Lowering a mode and tightening a setting (D-265) are allowed while a fief is suspended, and the owner's re-approval of a suspended fief (D-239) carries its mode and settings as one approval.

D-235, D-239, P-75, docs/DESIGN.md and docs/proposals/control-plane.md.