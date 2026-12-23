---
title: A fief whose value falls its drawdown limit below its peak is suspended and an attention item offers a sell-all; nothing sells by itself
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-246
  - decision:D-239
semantic_text: Each fief has a drawdown limit, a percentage above 0 and up to 100 the owner sets when approving it, with 20 suggested on the form and never applied for them; given its highest value so far and its value now, in the lease's currency, a fall from the peak that reaches the limit suspends an active fief for the drawdown limit and asks for an attention item offering the owner's sell-all, and sells nothing; at a limit of 100 only a fief whose value is zero is suspended; a fief that is not active is left as it is.
semantic_inventory:
  - claim_key: CLAIM-C2792472E554018F
    claim_text: Each fief has a drawdown limit, a percentage above 0 and up to 100 the owner sets when approving it, with 20 suggested on the form and never applied for them
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 157
    subjects:
      - fiefs.drawdown
  - claim_key: CLAIM-7948CFAFBA4CB42C
    claim_text: given its highest value so far and its value now, in the lease's currency, a fall from the peak that reaches the limit suspends an active fief for the drawdown limit and asks for an attention item offering the owner's sell-all, and sells nothing
    role: descriptive
    status: missing
    span:
      start: 159
      end: 404
    subjects:
      - fiefs.drawdown
  - claim_key: CLAIM-EFBC453AB5E640CC
    claim_text: at a limit of 100 only a fief whose value is zero is suspended
    role: descriptive
    status: missing
    span:
      start: 406
      end: 468
    subjects:
      - fiefs.drawdown
  - claim_key: CLAIM-9ECB4DFB6DAA806C
    claim_text: a fief that is not active is left as it is
    role: descriptive
    status: missing
    span:
      start: 470
      end: 512
    subjects:
      - fiefs.drawdown
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ae87b1112e66c3e47ded0f95b4eef4a7c92f08f9528df561d6074edeb621a55a
logic_claims:
  - CLAIM-C2792472E554018F
  - CLAIM-7948CFAFBA4CB42C
  - CLAIM-EFBC453AB5E640CC
  - CLAIM-9ECB4DFB6DAA806C
origin:
  kind: agent
  ref: Author decisions D-242, D-265 and D-266 in section 4 of docs/DESIGN.md and the rulings P-75 to P-77 in docs/proposals/control-plane.md (branch ccr-10de05b3-q4kiz2 at 1831d310), with the coordinator session's brief, 2026-12-23
  recorded_at: '2026-12-23T09:53:39.020Z'
rationale: Reason not stated beyond the decisions' own text
id: REQ-fiefs-drawdown-limit
type: req
---
Each fief has a drawdown limit, a percentage above 0 and up to 100 the owner sets when approving it, with 20 suggested on the form and never applied for them; given its highest value so far and its value now, in the lease's currency, a fall from the peak that reaches the limit suspends an active fief for the drawdown limit and asks for an attention item offering the owner's sell-all, and sells nothing; at a limit of 100 only a fief whose value is zero is suspended; a fief that is not active is left as it is.

## Context

Reason not stated beyond the texts quoted below.

## Source

> Each fief has a drawdown limit, a percentage the owner sets. When the fief's value falls that far below its highest value so far, the fief is suspended and an attention item (D-130) offers the same separately confirmed sale. Nothing sells by itself. The limit is above 0 and at most 100%, and the approval form suggests 20%. At 100% only a fief that has lost everything is suspended. The fall is measured per unit (D-272).
>
> A fief's lifecycle:

D-246, D-239, docs/DESIGN.md and docs/proposals/control-plane.md.