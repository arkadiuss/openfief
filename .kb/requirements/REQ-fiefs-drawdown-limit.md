---
title: A fief whose value falls its drawdown limit below its peak is suspended and an attention item offers a sell-all; nothing sells by itself
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-246
  - decision:D-239
semantic_text: Each fief has a drawdown limit, a percentage above 0 and up to 100 the owner sets when approving it; given its highest value so far and its value now, in the lease's currency, a fall from the peak that reaches the limit suspends an active fief for the drawdown limit and asks for an attention item offering the owner's sell-all, and sells nothing; a fief that is not active is left as it is.
semantic_inventory:
  - claim_key: CLAIM-AD3A9F0E622788CF
    claim_text: Each fief has a drawdown limit, a percentage above 0 and up to 100 the owner sets when approving it
    role: normative
    status: missing
    span:
      start: 0
      end: 99
    subjects:
      - fiefs.drawdown
  - claim_key: CLAIM-7948CFAFBA4CB42C
    claim_text: given its highest value so far and its value now, in the lease's currency, a fall from the peak that reaches the limit suspends an active fief for the drawdown limit and asks for an attention item offering the owner's sell-all, and sells nothing
    role: descriptive
    status: missing
    span:
      start: 101
      end: 346
    subjects:
      - fiefs.drawdown
  - claim_key: CLAIM-9ECB4DFB6DAA806C
    claim_text: a fief that is not active is left as it is
    role: descriptive
    status: missing
    span:
      start: 348
      end: 390
    subjects:
      - fiefs.drawdown
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a021ae2bc826de3d40b96daa9783a29ef240ebcca6ce6ce1e2ee2394e62410cc
logic_claims:
  - CLAIM-AD3A9F0E622788CF
  - CLAIM-7948CFAFBA4CB42C
  - CLAIM-9ECB4DFB6DAA806C
origin:
  kind: agent
  ref: Author decisions D-235 to D-249 in section 4 of docs/DESIGN.md (branch ccr-10de05b3-q4kiz2), with the coordinator session's rulings on manual mode (P-70 not decided) and price bands (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-23T08:49:15.921Z'
rationale: Reason not stated beyond the decisions' own text
id: REQ-fiefs-drawdown-limit
type: req
---
Each fief has a drawdown limit, a percentage above 0 and up to 100 the owner sets when approving it; given its highest value so far and its value now, in the lease's currency, a fall from the peak that reaches the limit suspends an active fief for the drawdown limit and asks for an attention item offering the owner's sell-all, and sells nothing; a fief that is not active is left as it is.

## Context

Reason not stated beyond the decisions' own text

## Source

> Each fief has a drawdown limit, a percentage the owner sets. When the fief's value falls that far below its highest value so far, the fief is suspended and an attention item (D-130) offers the same separately confirmed sale. Nothing sells by itself.
>
> active --> active: lease or mode change approved; active --> suspended: kill, lease breach, drawdown limit, reconciliation mismatch

D-246, D-239, docs/DESIGN.md.
