---
title: Following proposal P-25, pending the author's decision, an intent moves only along P-25's edges and every other transition is refused with a typed error
status: open
firmness: default
semantic_text: Following proposal P-25, pending the author's decision, an intent and its order move only along the edges of P-25's lifecycle diagram, and every other transition is refused with a typed transition error; a rejection carries a deny, a reservation an allow or needs-approval naming it, and an intent whose policy needs the owner is never auto-approved.
tags:
  - control-plane
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:12:05.971Z'
semantic_inventory:
  - claim_key: CLAIM-461EFE6A44041855
    claim_text: Following proposal P-25, pending the author's decision, an intent and its order move only along the edges of P-25's lifecycle diagram, and every other transition is refused with a typed transition error
    role: descriptive
    status: missing
    span:
      start: 0
      end: 202
    subjects:
      - execution.intent_lifecycle
  - claim_key: CLAIM-87F5AB9C59C4F577
    claim_text: a rejection carries a deny, a reservation an allow or needs-approval naming it, and an intent whose policy needs the owner is never auto-approved
    role: descriptive
    status: missing
    span:
      start: 204
      end: 349
    subjects:
      - execution.intent_lifecycle
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7e0d6e6ab2b8a6168daf8c5878449520405cc4160c86c2939963e63a56411aa1
logic_claims:
  - CLAIM-461EFE6A44041855
  - CLAIM-87F5AB9C59C4F577
id: REQ-execution-lifecycle
type: req
---
Following proposal P-25, pending the author's decision, an intent and its order move only along the edges of P-25's lifecycle diagram, and every other transition is refused with a typed transition error; a rejection carries a deny, a reservation an allow or needs-approval naming it, and an intent whose policy needs the owner is never auto-approved.

## Context

The coordinator session asked for pure domain code for M1's offensive agents, on a branch that does not merge until the author answers the design questions. The behaviour follows a proposal in docs/proposals/control-plane.md, which is not a decision: this requirement is default strength, records no approval, and stands only until the author decides that proposal, when it is confirmed, changed or closed. Reason not stated beyond the proposal's own text.

## Source

> The intent → order → fill lifecycle (P-25), with partial and final fills, cancel, reject and expire. Every edge in the diagram is tested, and every other edge is refused.

Coordinator brief, 2026-12-22.