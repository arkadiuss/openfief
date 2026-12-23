---
title: An intent follows the path of its fief's mode along D-249's edges and every other transition is refused with a typed error
status: open
firmness: exploratory
semantic_text: An intent and its order move only along the edges of D-249's two machines, the intent's path set by its fief's mode, and every other transition is refused with a typed transition error; in draft_only mode no intent is submitted; in approve_each and manual mode a reserved intent awaits the owner, who approves it in approve_each and places it by hand in manual, and in autotrade mode it is routed without the owner; an order placed by hand starts working when the owner hands it in with the intent's quantity and limit, and its fills are booked as a routed order's are, with no matching of imported transactions; a kill or expiry releases an unrouted reservation outright and cancels a routed or working order, releasing only what the broker confirms unfilled; an order cancelled with nothing filled is refused a commit and releases its intent, with its whole reservation to release; a rejection carries a deny and a reservation an allow naming it.
tags:
  - control-plane
  - decision:D-249
  - decision:D-235
  - decision:D-242
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:31.268Z'
semantic_inventory:
  - claim_key: CLAIM-E17B3A4B2895F4D5
    claim_text: An intent and its order move only along the edges of D-249's two machines, the intent's path set by its fief's mode, and every other transition is refused with a typed transition error
    role: descriptive
    status: missing
    span:
      start: 0
      end: 184
    subjects:
      - execution.intent_lifecycle
  - claim_key: CLAIM-07480E485D3C83DA
    claim_text: in draft_only mode no intent is submitted
    role: descriptive
    status: missing
    span:
      start: 186
      end: 227
    subjects:
      - execution.intent_lifecycle
  - claim_key: CLAIM-06169C3F6040B6C7
    claim_text: in approve_each and manual mode a reserved intent awaits the owner, who approves it in approve_each and places it by hand in manual, and in autotrade mode it is routed without the owner
    role: descriptive
    status: missing
    span:
      start: 229
      end: 414
    subjects:
      - execution.intent_lifecycle
  - claim_key: CLAIM-F0EABA2B0DF2D06D
    claim_text: an order placed by hand starts working when the owner hands it in with the intent's quantity and limit, and its fills are booked as a routed order's are, with no matching of imported transactions
    role: normative
    status: ontology_gap
    span:
      start: 416
      end: 611
    subjects:
      - execution.intent_lifecycle
  - claim_key: CLAIM-EC5F95E848188E5F
    claim_text: a kill or expiry releases an unrouted reservation outright and cancels a routed or working order, releasing only what the broker confirms unfilled
    role: descriptive
    status: missing
    span:
      start: 613
      end: 759
    subjects:
      - execution.intent_lifecycle
  - claim_key: CLAIM-0B091FD3796A8129
    claim_text: an order cancelled with nothing filled is refused a commit and releases its intent, with its whole reservation to release
    role: descriptive
    status: missing
    span:
      start: 761
      end: 882
    subjects:
      - execution.intent_lifecycle
  - claim_key: CLAIM-581CA44FFED678FD
    claim_text: a rejection carries a deny and a reservation an allow naming it
    role: descriptive
    status: missing
    span:
      start: 884
      end: 947
    subjects:
      - execution.intent_lifecycle
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7bdddee92637196febed12f6bcc0cabf38bb937ca9da60aeb96e61c7e6bfda04
logic_claims:
  - CLAIM-E17B3A4B2895F4D5
  - CLAIM-07480E485D3C83DA
  - CLAIM-06169C3F6040B6C7
  - CLAIM-F0EABA2B0DF2D06D
  - CLAIM-EC5F95E848188E5F
  - CLAIM-0B091FD3796A8129
  - CLAIM-581CA44FFED678FD
id: REQ-execution-lifecycle
type: req
rationale: Reason not stated beyond the decisions' own text
---
An intent and its order move only along the edges of D-249's two machines, the intent's path set by its fief's mode, and every other transition is refused with a typed transition error; in draft_only mode no intent is submitted; in approve_each and manual mode a reserved intent awaits the owner, who approves it in approve_each and places it by hand in manual, and in autotrade mode it is routed without the owner; an order placed by hand starts working when the owner hands it in with the intent's quantity and limit, and its fills are booked as a routed order's are, with no matching of imported transactions; a kill or expiry releases an unrouted reservation outright and cancels a routed or working order, releasing only what the broker confirms unfilled; an order cancelled with nothing filled is refused a commit and releases its intent, with its whole reservation to release; a rejection carries a deny and a reservation an allow naming it.

## Context

Reason not stated beyond the decisions' own text

## Source

> reserved --> awaiting: approve-each or manual mode; reserved --> routed: autotrade mode; awaiting --> routed: approved with passkey, or placed by hand
>
> Manual: for an account with no trading connection. OpenFief shows the order, the owner places it by hand at the institution, and it is matched when the import arrives.
>
> A rule allows or denies; none asks for the owner's approval, which only the fief's mode does (D-235).

D-249, D-235, D-242, docs/DESIGN.md and docs/proposals/control-plane.md.