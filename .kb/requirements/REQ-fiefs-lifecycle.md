---
title: Following proposal P-24, pending the author's decision, a fief moves only along P-24's edges and every other transition is refused with a typed error
status: open
firmness: default
semantic_text: Following proposal P-24, pending the author's decision, a fief moves only along the edges of P-24's lifecycle diagram, and every other transition is refused with a typed transition error; closing requires no reservation and no holdings left, and only an active fief reserves.
tags:
  - control-plane
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:11:56.907Z'
semantic_inventory:
  - claim_key: CLAIM-38884A126BFB9B81
    claim_text: Following proposal P-24, pending the author's decision, a fief moves only along the edges of P-24's lifecycle diagram, and every other transition is refused with a typed transition error
    role: descriptive
    status: missing
    span:
      start: 0
      end: 186
    subjects:
      - fiefs.lifecycle
  - claim_key: CLAIM-E1A6CC9F6EBD582D
    claim_text: closing requires no reservation and no holdings left, and only an active fief reserves
    role: normative
    status: missing
    span:
      start: 188
      end: 274
    subjects:
      - fiefs.lifecycle
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 83a1744db831c963e1fbe829afb33c5c69d668e5301139ec02e22a45979d8146
logic_claims:
  - CLAIM-38884A126BFB9B81
  - CLAIM-E1A6CC9F6EBD582D
id: REQ-fiefs-lifecycle
type: req
---
Following proposal P-24, pending the author's decision, a fief moves only along the edges of P-24's lifecycle diagram, and every other transition is refused with a typed transition error; closing requires no reservation and no holdings left, and only an active fief reserves.

## Context

The coordinator session asked for pure domain code for M1's offensive agents, on a branch that does not merge until the author answers the design questions. The behaviour follows a proposal in docs/proposals/control-plane.md, which is not a decision: this requirement is default strength, records no approval, and stands only until the author decides that proposal, when it is confirmed, changed or closed. Reason not stated beyond the proposal's own text.

## Source

> The fief lifecycle (P-24): every edge in the proposal's diagram is a tested transition, and every other edge is refused with a typed error.

Coordinator brief, 2026-12-22.