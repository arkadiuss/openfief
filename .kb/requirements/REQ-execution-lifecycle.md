---
title: An intent follows the path of its fief's mode along D-249's edges and every other transition is refused with a typed error
status: open
firmness: exploratory
semantic_text: An intent and its order move only along the edges of D-249's two machines, the intent's path set by the mode its fief had when it was submitted, and every other transition is refused with a typed transition error; in draft_only mode no intent is submitted; in approve_each and manual mode a reserved intent awaits the owner, who approves it in approve_each and places it by hand in manual, and in autotrade mode it is routed without the owner unless its policy needs the owner; a manual intent's order starts working when the owner hands it in with the intent's quantity and limit, and its fills are booked as a routed order's are, with no matching of imported transactions; a kill or expiry releases an unrouted reservation outright and cancels a routed or working order, releasing only what the broker confirms unfilled; a rejection carries a deny, a reservation an allow or needs-approval naming it, and an intent whose policy needs the owner is never auto-approved.
tags:
  - control-plane
  - decision:D-249
  - decision:D-235
origin:
  kind: agent
  ref: Author decisions D-235 to D-249 in section 4 of docs/DESIGN.md (branch ccr-10de05b3-q4kiz2), with the coordinator session's rulings on manual mode (P-70 not decided) and price bands (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-23T08:49:28.448Z'
semantic_inventory:
  - claim_key: CLAIM-69DDF2655A53A90D
    claim_text: An intent and its order move only along the edges of D-249's two machines, the intent's path set by the mode its fief had when it was submitted, and every other transition is refused with a typed transition error
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 212
    subjects:
      - execution.intent_lifecycle
  - claim_key: CLAIM-07480E485D3C83DA
    claim_text: in draft_only mode no intent is submitted
    role: descriptive
    status: missing
    span:
      start: 214
      end: 255
    subjects:
      - execution.intent_lifecycle
  - claim_key: CLAIM-9E416E54C50DE390
    claim_text: in approve_each and manual mode a reserved intent awaits the owner, who approves it in approve_each and places it by hand in manual, and in autotrade mode it is routed without the owner unless its policy needs the owner
    role: exception
    status: ontology_gap
    span:
      start: 257
      end: 476
    subjects:
      - execution.intent_lifecycle
  - claim_key: CLAIM-33C7EE90B30701AF
    claim_text: a manual intent's order starts working when the owner hands it in with the intent's quantity and limit, and its fills are booked as a routed order's are, with no matching of imported transactions
    role: normative
    status: ontology_gap
    span:
      start: 478
      end: 673
    subjects:
      - execution.intent_lifecycle
  - claim_key: CLAIM-EC5F95E848188E5F
    claim_text: a kill or expiry releases an unrouted reservation outright and cancels a routed or working order, releasing only what the broker confirms unfilled
    role: descriptive
    status: missing
    span:
      start: 675
      end: 821
    subjects:
      - execution.intent_lifecycle
  - claim_key: CLAIM-87F5AB9C59C4F577
    claim_text: a rejection carries a deny, a reservation an allow or needs-approval naming it, and an intent whose policy needs the owner is never auto-approved
    role: descriptive
    status: missing
    span:
      start: 823
      end: 968
    subjects:
      - execution.intent_lifecycle
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 27123da19a78088d7b0c392bf76bd019aea7f67b5e5a80ba939052a0577799ce
logic_claims:
  - CLAIM-69DDF2655A53A90D
  - CLAIM-07480E485D3C83DA
  - CLAIM-9E416E54C50DE390
  - CLAIM-33C7EE90B30701AF
  - CLAIM-EC5F95E848188E5F
  - CLAIM-87F5AB9C59C4F577
id: REQ-execution-lifecycle
type: req
rationale: Reason not stated beyond the decisions' own text
---
An intent and its order move only along the edges of D-249's two machines, the intent's path set by the mode its fief had when it was submitted, and every other transition is refused with a typed transition error; in draft_only mode no intent is submitted; in approve_each and manual mode a reserved intent awaits the owner, who approves it in approve_each and places it by hand in manual, and in autotrade mode it is routed without the owner unless its policy needs the owner; a manual intent's order starts working when the owner hands it in with the intent's quantity and limit, and its fills are booked as a routed order's are, with no matching of imported transactions; a kill or expiry releases an unrouted reservation outright and cancels a routed or working order, releasing only what the broker confirms unfilled; a rejection carries a deny, a reservation an allow or needs-approval naming it, and an intent whose policy needs the owner is never auto-approved.

## Context

Reason not stated beyond the decisions' own text

## Source

> reserved --> awaiting: approve-each or manual mode; reserved --> routed: autotrade mode; awaiting --> routed: approved with passkey, or placed by hand
>
> Manual: for an account with no trading connection. OpenFief shows the order, the owner places it by hand at the institution, and it is matched when the import arrives.
>
> Coordinator: build the state path only (reserved, awaiting, routed on placed by hand, then booking a fill handed in); matching an imported transaction is only proposed (P-70), so write no matcher.

D-249, D-235, docs/DESIGN.md.
