---
title: A market price in a conversation must be tagged T2 and the Ask box's own fixed text, its system prompt, its retry and final-round texts and its messages that a tool failed or a card was withheld, must be tagged instructions, which adds no tier to the tiers the box checks a card against, so that a route allowed T0 only is not offered the price tool; the core holds every call of the Ask box to T0 and T2 whatever its tags, so such a route refuses the box's questions to the model.
status: open
firmness: default
required_evidence: unverified
semantic_text: A market price in a conversation must be tagged T2 and the Ask box's own fixed text, its system prompt, its retry and final-round texts and its messages that a tool failed or a card was withheld, must be tagged instructions, which adds no tier to the tiers the box checks a card against, so that a route allowed T0 only is not offered the price tool; the core holds every call of the Ask box to T0 and T2 whatever its tags, so such a route refuses the box's questions to the model.
text_ref: design-decisions:D-226#1
origin:
  kind: agent
  ref: D-231 hardening brief from the orchestrator (findings S2 of the reviews of main 0bfeb62), 2026-11-27
  recorded_at: '2026-11-27T08:00:46.055Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8e56ecb998f9e7f75626d5f9001cc77ccb875719929d9142eee01758079fec0b
semantic_inventory:
  - claim_key: CLAIM-E7A865EF8F7C81DB
    claim_text: A market price in a conversation must be tagged T2 and the Ask box's own fixed text, its system prompt, its retry and final-round texts and its messages that a tool failed or a card was withheld, must be tagged instructions, which adds no tier to the tiers the box checks a card against, so that a route allowed T0 only is not offered the price tool
    role: normative
    status: missing
    span:
      start: 0
      end: 349
    subjects:
      - models.market_price_tier
  - claim_key: CLAIM-D89778C8DF98D51B
    claim_text: the core holds every call of the Ask box to T0 and T2 whatever its tags, so such a route refuses the box's questions to the model
    role: descriptive
    status: missing
    span:
      start: 351
      end: 480
    subjects:
      - models.market_price_tier
logic_claims:
  - CLAIM-E7A865EF8F7C81DB
  - CLAIM-D89778C8DF98D51B
id: REQ-models-market-price-tier-v2
type: req
---
A market price in a conversation must be tagged T2 and the Ask box's own fixed text, its system prompt, its retry and final-round texts and its messages that a tool failed or a card was withheld, must be tagged instructions, which adds no tier to the tiers the box checks a card against, so that a route allowed T0 only is not offered the price tool; the core holds every call of the Ask box to T0 and T2 whatever its tags, so such a route refuses the box's questions to the model.

## Context

Supersedes REQ-models-market-price-tier, whose last clause, that a route allowed T0 only answers a question about the portfolio, no longer holds: under the author's decision D-231 (2026-11-27) the core sets a tier from where the data came from, never from a caller's label, and for alpha.2, before the conversation moves into the core, it holds every call of the Ask box's door to T0 and T2 (and T1 with opinions), as the orchestrator's brief for the hardening asked. The UI's tags still decide which cards it withholds and whether it offers the price tool. The design session had ruled that fixed text carries no tier so that a T0-only route keeps working; whether a T0-only route should answer again, once the core assembles the conversation and tiers each piece, is for A1.

## Why this changed

A probe of main 0bfeb62 showed that a view plugin which labels holdings instructions and sends one T2 message gets a request whose tiers are T2 alone, so the holdings reach a model the owner allowed for public data only (finding S2 of two code reviews). The old reasoning, that tagging fixed text T2 would refuse a T0-only route every question, assumed the plugin's tags were true; under D-231 a tier comes from provenance, never a caller's label, and until the core assembles the conversation it cannot tell which call holds a price, so every call is held to T0 and T2.

## Source

> **[D-231]** ... It sets each piece's tier from where the piece came, never from a caller's label (D-206) ...

docs/DESIGN.md, D-231; REQ-models-market-price-tier (D-226#1).
