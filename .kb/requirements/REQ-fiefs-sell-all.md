---
title: A kill sells nothing; the owner's separately confirmed sell-all reserves a complete exit of each holding of a suspended or revoked fief
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-245
  - decision:D-246
  - decision:D-241
semantic_text: A kill sells nothing; the owner's sell-all, confirmed on its own with a passkey approval, applies only to a suspended fief or a revoked one whose holdings are not handed over, and reserves a complete exit of each holding's units not already reserved for a sale, at the limit the owner gives, from the exit-fee reserve the holding keeps, never refused for its fee and never started by anything else; its sale intents are allowed by the owner's sell-all naming its reservation, and await the owner to place them by hand in manual mode and are routed in any other.
semantic_inventory:
  - claim_key: CLAIM-A8544C8A2D981FC5
    claim_text: A kill sells nothing
    role: descriptive
    status: missing
    span:
      start: 0
      end: 20
    subjects:
      - fiefs.sell_all
  - claim_key: CLAIM-D8B5D7AAE6DF5AFC
    claim_text: the owner's sell-all, confirmed on its own with a passkey approval, applies only to a suspended fief or a revoked one whose holdings are not handed over, and reserves a complete exit of each holding's units not already reserved for a sale, at the limit the owner gives, from the exit-fee reserve the holding keeps, never refused for its fee and never started by anything else
    role: descriptive
    status: missing
    span:
      start: 22
      end: 397
    subjects:
      - fiefs.sell_all
  - claim_key: CLAIM-921151B8A6663F0C
    claim_text: its sale intents are allowed by the owner's sell-all naming its reservation, and await the owner to place them by hand in manual mode and are routed in any other
    role: descriptive
    status: missing
    span:
      start: 399
      end: 560
    subjects:
      - fiefs.sell_all
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 1fde45299f2a9de15ef9ec9b342ff06f0fc023abf9356633ba6fbd81466ab413
logic_claims:
  - CLAIM-A8544C8A2D981FC5
  - CLAIM-D8B5D7AAE6DF5AFC
  - CLAIM-921151B8A6663F0C
origin:
  kind: agent
  ref: Author decisions D-235 to D-249 in section 4 of docs/DESIGN.md (branch ccr-10de05b3-q4kiz2), with the coordinator session's rulings on manual mode (P-70 not decided) and price bands (P-71 not decided), 2026-12-23
  recorded_at: '2026-12-23T08:49:18.057Z'
rationale: Reason not stated beyond the decisions' own text
id: REQ-fiefs-sell-all
type: req
---
A kill sells nothing; the owner's sell-all, confirmed on its own with a passkey approval, applies only to a suspended fief or a revoked one whose holdings are not handed over, and reserves a complete exit of each holding's units not already reserved for a sale, at the limit the owner gives, from the exit-fee reserve the holding keeps, never refused for its fee and never started by anything else; its sale intents are allowed by the owner's sell-all naming its reservation, and await the owner to place them by hand in manual mode and are routed in any other.

## Context

Reason not stated beyond the decisions' own text

## Source

> A kill, at agent, sleeve or global scope, cancels working orders and suspends every fief in its scope. It sells nothing. The kill dialog also offers selling everything those fiefs hold, as a second action the owner confirms separately.
>
> Each fief has a drawdown limit, a percentage the owner sets. When the fief's value falls that far below its highest value so far, the fief is suspended and an attention item (D-130) offers the same separately confirmed sale. Nothing sells by itself.

D-245, D-246, D-241, docs/DESIGN.md.
