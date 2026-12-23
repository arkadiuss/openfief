---
title: Every step of an agent's intent takes its own active fief as it is, lowering to manual sends a reserved intent to the owner, and a change that leaves out an open reservation's intent is refused
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-235
  - decision:D-239
  - decision:D-268
  - decision:D-269
semantic_text: Every step of an agent's intent towards an order takes the intent's own fief as it is now and is refused unless that fief is active; lowering the mode to manual sends a reserved intent to the owner as lowering it to approve_each does; an intent awaiting the owner stays there after a raise until they decide or it expires; no mode change touches a sell-all's intent; a move out of manual is refused while an intent waits whether it goes up or down; a lowering or a move out of manual that leaves out the intent of an open reservation is refused.
rationale: Reason not stated beyond the decisions' own text
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:21.116Z'
semantic_inventory:
  - claim_key: CLAIM-476DC9D807ED68A0
    claim_text: Every step of an agent's intent towards an order takes the intent's own fief as it is now and is refused unless that fief is active
    role: exception
    status: missing
    span:
      start: 0
      end: 131
    subjects:
      - execution.mode_at_routing
  - claim_key: CLAIM-8CD0831746E3934D
    claim_text: lowering the mode to manual sends a reserved intent to the owner as lowering it to approve_each does
    role: descriptive
    status: missing
    span:
      start: 133
      end: 233
    subjects:
      - execution.mode_at_routing
  - claim_key: CLAIM-3D328D08FC2D1284
    claim_text: an intent awaiting the owner stays there after a raise until they decide or it expires
    role: descriptive
    status: missing
    span:
      start: 235
      end: 321
    subjects:
      - execution.mode_at_routing
  - claim_key: CLAIM-52944D06F174A676
    claim_text: no mode change touches a sell-all's intent
    role: descriptive
    status: missing
    span:
      start: 323
      end: 365
    subjects:
      - execution.mode_at_routing
  - claim_key: CLAIM-1E84BB32AFC572F6
    claim_text: a move out of manual is refused while an intent waits whether it goes up or down
    role: descriptive
    status: missing
    span:
      start: 367
      end: 447
    subjects:
      - execution.mode_at_routing
  - claim_key: CLAIM-34F58786E8014148
    claim_text: a lowering or a move out of manual that leaves out the intent of an open reservation is refused
    role: descriptive
    status: missing
    span:
      start: 449
      end: 544
    subjects:
      - execution.mode_at_routing
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d0fb42468fdf7c35595da01dc24a40e3de9ad5f76eb567ce9bf4b2ea1d618ee8
logic_claims:
  - CLAIM-476DC9D807ED68A0
  - CLAIM-8CD0831746E3934D
  - CLAIM-3D328D08FC2D1284
  - CLAIM-52944D06F174A676
  - CLAIM-1E84BB32AFC572F6
  - CLAIM-34F58786E8014148
id: REQ-execution-mode-at-routing
type: req
---
Every step of an agent's intent towards an order takes the intent's own fief as it is now and is refused unless that fief is active; lowering the mode to manual sends a reserved intent to the owner as lowering it to approve_each does; an intent awaiting the owner stays there after a raise until they decide or it expires; no mode change touches a sell-all's intent; a move out of manual is refused while an intent waits whether it goes up or down; a lowering or a move out of manual that leaves out the intent of an open reservation is refused.

## Context

Reason not stated beyond the texts quoted below.

## Source

> Every fief has a mode, which the owner sets.
>
> A fief's lifecycle:
>
> The gateway reads a fief's mode when it would route an intent, so an intent doesn't keep the mode it was sent under. Lowering the mode applies at once to every intent not yet routed: to approve-each, a reserved intent waits for the owner; to draft-only, reserved and waiting intents are released. It doesn't touch orders already routed, which a kill stops. Raising the mode never changes an intent already waiting.
>
> The account decides which modes a fief can have: manual only on an account with no trading connection, approve-each and autotrade only on an account with one, and draft-only on either. When an account gains a connection, the move out of manual is refused while any intent or any order of the owner's own sale still waits, since only the owner knows which were placed by hand.

D-235, D-239, D-268, D-269, docs/DESIGN.md and docs/proposals/control-plane.md.