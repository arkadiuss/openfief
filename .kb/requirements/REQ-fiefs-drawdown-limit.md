---
title: A fief whose value falls its drawdown limit below its peak is suspended and an attention item offers a sell-all; nothing sells by itself
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-246
  - decision:D-239
semantic_text: The approval form suggests a drawdown limit of 20 percent, which is never applied for the owner; given a fief's highest value so far and its value now, in the lease's currency, a fall from the peak that reaches the limit suspends an active fief for the drawdown limit and asks for an attention item offering the owner's sell-all, and sells nothing; a fief that is not active is left as it is.
semantic_inventory:
  - claim_key: CLAIM-955268941E3457F5
    claim_text: The approval form suggests a drawdown limit of 20 percent, which is never applied for the owner
    role: descriptive
    status: missing
    span:
      start: 0
      end: 95
    subjects:
      - fiefs.drawdown
  - claim_key: CLAIM-9A01DC9B7DE6B4FF
    claim_text: given a fief's highest value so far and its value now, in the lease's currency, a fall from the peak that reaches the limit suspends an active fief for the drawdown limit and asks for an attention item offering the owner's sell-all, and sells nothing
    role: descriptive
    status: missing
    span:
      start: 97
      end: 347
    subjects:
      - fiefs.drawdown
  - claim_key: CLAIM-9ECB4DFB6DAA806C
    claim_text: a fief that is not active is left as it is
    role: descriptive
    status: missing
    span:
      start: 349
      end: 391
    subjects:
      - fiefs.drawdown
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2e3ea4305abad9450b8747ba676c6d9ece6d5439eb18aabeb1b2a28831568465
logic_claims:
  - CLAIM-955268941E3457F5
  - CLAIM-9A01DC9B7DE6B4FF
  - CLAIM-9ECB4DFB6DAA806C
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:39.020Z'
rationale: Reason not stated beyond the decisions' own text
id: REQ-fiefs-drawdown-limit
type: req
---
The approval form suggests a drawdown limit of 20 percent, which is never applied for the owner; given a fief's highest value so far and its value now, in the lease's currency, a fall from the peak that reaches the limit suspends an active fief for the drawdown limit and asks for an attention item offering the owner's sell-all, and sells nothing; a fief that is not active is left as it is.

## Context

Reason not stated beyond the texts quoted below.

## Source

> Each fief has a drawdown limit, a percentage the owner sets. When the fief's value falls that far below its highest value so far, the fief is suspended and an attention item (D-130) offers the same separately confirmed sale. Nothing sells by itself. The limit is above 0 and at most 100%, and the approval form suggests 20%. At 100% only a fief that has lost everything is suspended. The fall is measured per unit (D-272).
>
> A fief's lifecycle:

D-246, D-239, docs/DESIGN.md and docs/proposals/control-plane.md.