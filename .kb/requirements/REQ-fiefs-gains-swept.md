---
title: Following proposal P-12, pending the author's decision, sale proceeds return up to the lease and the rest is swept to the sleeve
status: open
firmness: default
semantic_text: Following proposal P-12, pending the author's decision, a sale's proceeds return to a fief's available amount only up to its lease and the rest is swept to the offensive sleeve, so a gain adds no buying power, while a realized loss shrinks the available amount until a later gain or a top-up wins it back.
tags:
  - control-plane
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:12:02.912Z'
semantic_inventory:
  - claim_key: CLAIM-65E605CA463B008D
    claim_text: Following proposal P-12, pending the author's decision, a sale's proceeds return to a fief's available amount only up to its lease and the rest is swept to the offensive sleeve, so a gain adds no buying power, while a realized loss shrinks the available amount until a later gain or a top-up wins it back
    role: descriptive
    status: missing
    span:
      start: 0
      end: 304
    subjects:
      - fiefs.sale_proceeds
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8aa34dbf7364fd4930f18f66e8af410f85922d64eb4e0e3d50e088f006515d3b
logic_claims:
  - CLAIM-65E605CA463B008D
id: REQ-fiefs-gains-swept
type: req
---
Following proposal P-12, pending the author's decision, a sale's proceeds return to a fief's available amount only up to its lease and the rest is swept to the offensive sleeve, so a gain adds no buying power, while a realized loss shrinks the available amount until a later gain or a top-up wins it back.

## Context

The coordinator session asked for pure domain code for M1's offensive agents, on a branch that does not merge until the author answers the design questions. The behaviour follows a proposal in docs/proposals/control-plane.md, which is not a decision: this requirement is default strength, records no approval, and stands only until the author decides that proposal, when it is confirmed, changed or closed. Reason not stated beyond the proposal's own text.

## Source

> proceeds returned up to the lease, with the excess swept to the sleeve; gains add no buying power.

Coordinator brief, 2026-12-22.