---
title: Following proposal P-25, pending the author's decision, an intent accepts only fills within its limit and its order's remaining units
status: open
firmness: default
semantic_text: Following proposal P-25, pending the author's decision, an intent accepts a fill only when it is positive, in the limit price's currency, at or within the limit price and for no more units than the order has left; a fill that leaves units open is a partial fill and the one that fills the rest is the final fill.
tags:
  - control-plane
origin:
  kind: agent
  ref: 'Phase 3 M1 domain brief from the coordinator session, 2026-12-22: pure fiefs and execution domain code following P-12, P-13, P-24, P-25 and P-27 of docs/proposals/control-plane.md, on a branch that does not merge until the author decides them'
  recorded_at: '2026-12-22T23:12:09.835Z'
semantic_inventory:
  - claim_key: CLAIM-B73A1F905130311E
    claim_text: Following proposal P-25, pending the author's decision, an intent accepts a fill only when it is positive, in the limit price's currency, at or within the limit price and for no more units than the order has left
    role: normative
    status: missing
    span:
      start: 0
      end: 212
    subjects:
      - execution.fills
  - claim_key: CLAIM-643E3460DCBD4A68
    claim_text: a fill that leaves units open is a partial fill and the one that fills the rest is the final fill
    role: descriptive
    status: missing
    span:
      start: 214
      end: 311
    subjects:
      - execution.fills
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 40dee7e60e841b20ed553f96c6b638c68ac6c89d6db195724dcd5e9f97b44a8b
logic_claims:
  - CLAIM-B73A1F905130311E
  - CLAIM-643E3460DCBD4A68
id: REQ-execution-fills-within-order
type: req
---
Following proposal P-25, pending the author's decision, an intent accepts a fill only when it is positive, in the limit price's currency, at or within the limit price and for no more units than the order has left; a fill that leaves units open is a partial fill and the one that fills the rest is the final fill.

## Context

The coordinator session asked for pure domain code for M1's offensive agents, on a branch that does not merge until the author answers the design questions. The behaviour follows a proposal in docs/proposals/control-plane.md, which is not a decision: this requirement is default strength, records no approval, and stands only until the author decides that proposal, when it is confirmed, changed or closed. Reason not stated beyond the proposal's own text.

## Source

> The intent → order → fill lifecycle (P-25), with partial and final fills, cancel, reject and expire.

Coordinator brief, 2026-12-22.