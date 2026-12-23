---
title: A fief moves only along D-239's edges and every other transition is refused with a typed error
status: open
firmness: exploratory
semantic_text: A fief moves only along the edges of D-239's lifecycle diagram, and every other transition is refused with a typed transition error; an active fief's approved lease or mode change keeps it active, and a suspension names its cause, a kill, a lease breach, the drawdown limit or a reconciliation mismatch; only an active fief reserves for its agent, closing requires no reservation and no holdings left and never sells, and a revoked fief starts no sale but the owner's sell-all and books the fills of orders still at the broker until it hands its holdings over to the owner, after which nothing is booked to it; the hand-over runs only once every one of the fief's orders is confirmed done and is refused otherwise, and it is idempotent and records the time it is given as HandedOverAt.
tags:
  - control-plane
  - decision:D-239
  - decision:D-245
origin:
  kind: agent
  ref: Author decisions D-235 to D-249 in section 4 of docs/DESIGN.md (branch ccr-10de05b3-q4kiz2), with the coordinator session's rulings on manual mode (P-70 not decided) and price bands (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-23T08:49:25.807Z'
semantic_inventory:
  - claim_key: CLAIM-D85AEE188AC9A851
    claim_text: A fief moves only along the edges of D-239's lifecycle diagram, and every other transition is refused with a typed transition error
    role: descriptive
    status: missing
    span:
      start: 0
      end: 131
    subjects:
      - fiefs.lifecycle
  - claim_key: CLAIM-8CB50E8F6DAFE6C7
    claim_text: an active fief's approved lease or mode change keeps it active, and a suspension names its cause, a kill, a lease breach, the drawdown limit or a reconciliation mismatch
    role: descriptive
    status: missing
    span:
      start: 133
      end: 302
    subjects:
      - fiefs.lifecycle
  - claim_key: CLAIM-FFD8587C469A1B43
    claim_text: only an active fief reserves for its agent, closing requires no reservation and no holdings left and never sells, and a revoked fief starts no sale but the owner's sell-all and books the fills of orders still at the broker until it hands its holdings over to the owner, after which nothing is booked to it
    role: normative
    status: ontology_gap
    span:
      start: 304
      end: 609
    subjects:
      - fiefs.lifecycle
  - claim_key: CLAIM-EAE7DF28283D83B1
    claim_text: the hand-over runs only once every one of the fief's orders is confirmed done and is refused otherwise, and it is idempotent and records the time it is given as HandedOverAt
    role: descriptive
    status: missing
    span:
      start: 611
      end: 784
    subjects:
      - fiefs.lifecycle
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 9f955eb57f9ed21bc9c3af5b05a97e289090e63a5cc11a3e815a5f718d5d4b52
logic_claims:
  - CLAIM-D85AEE188AC9A851
  - CLAIM-8CB50E8F6DAFE6C7
  - CLAIM-FFD8587C469A1B43
  - CLAIM-EAE7DF28283D83B1
id: REQ-fiefs-lifecycle
type: req
rationale: Reason not stated beyond the decisions' own text
---
A fief moves only along the edges of D-239's lifecycle diagram, and every other transition is refused with a typed transition error; an active fief's approved lease or mode change keeps it active, and a suspension names its cause, a kill, a lease breach, the drawdown limit or a reconciliation mismatch; only an active fief reserves for its agent, closing requires no reservation and no holdings left and never sells, and a revoked fief starts no sale but the owner's sell-all and books the fills of orders still at the broker until it hands its holdings over to the owner, after which nothing is booked to it; the hand-over runs only once every one of the fief's orders is confirmed done and is refused otherwise, and it is idempotent and records the time it is given as HandedOverAt.

## Context

Reason not stated beyond the decisions' own text

## Source

> active --> active: lease or mode change approved; active --> suspended: kill, lease breach, drawdown limit, reconciliation mismatch

D-239, D-245, docs/DESIGN.md.
