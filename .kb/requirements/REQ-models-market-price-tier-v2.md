---
title: A market price in a conversation must be T2 and the Ask box's own fixed text, its system prompt, its retry and final-round texts and its messages that a tool failed or a card was withheld, must carry no tier, each placed by the core from where it came, a tool result by the tool the core ran and the system prompt as the role's instructions, never by the tier the caller labels it with, so that a route allowed T0 only answers a question about the portfolio and declines a price.
status: open
firmness: default
required_evidence: unverified
semantic_text: A market price in a conversation must be T2 and the Ask box's own fixed text, its system prompt, its retry and final-round texts and its messages that a tool failed or a card was withheld, must carry no tier, each placed by the core from where it came, a tool result by the tool the core ran and the system prompt as the role's instructions, never by the tier the caller labels it with, so that a route allowed T0 only answers a question about the portfolio and declines a price.
text_ref: design-decisions:D-226#1
origin:
  kind: agent
  ref: D-231 hardening brief from the orchestrator (findings S2 of the reviews of main 0bfeb62), 2026-11-27
  recorded_at: '2026-11-27T08:00:46.055Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4bb7796dd1818f23750f6fb87684c60b7977e8ff192a15c941be2890c25f3257
semantic_inventory:
  - claim_key: CLAIM-4594E08B2B013D8C
    claim_text: A market price in a conversation must be T2 and the Ask box's own fixed text, its system prompt, its retry and final-round texts and its messages that a tool failed or a card was withheld, must carry no tier, each placed by the core from where it came, a tool result by the tool the core ran and the system prompt as the role's instructions, never by the tier the caller labels it with, so that a route allowed T0 only answers a question about the portfolio and declines a price
    role: normative
    status: missing
    span:
      start: 0
      end: 478
    subjects:
      - ask_box.conversation_tiers
logic_claims:
  - CLAIM-4594E08B2B013D8C
id: REQ-models-market-price-tier-v2
type: req
---
A market price in a conversation must be T2 and the Ask box's own fixed text, its system prompt, its retry and final-round texts and its messages that a tool failed or a card was withheld, must carry no tier, each placed by the core from where it came, a tool result by the tool the core ran and the system prompt as the role's instructions, never by the tier the caller labels it with, so that a route allowed T0 only answers a question about the portfolio and declines a price.

## Context

Reworded 2026-12-23 with D-231's move of the conversation into the core: the core runs the tools itself, so there is no caller's label left to ignore; the tiers are the same. The history below describes the door it replaced.

Supersedes REQ-models-market-price-tier, which had the UI's tags decide. Under the author's decision D-231 (2026-11-27) the core sets a tier from where the data came from, never from a caller's label. A first hardening for alpha.2 held every call of the Ask box's door to T0 and T2, which lost the T0-only route this requirement keeps; the author rejected that, and the core now places each piece: the question T0, a tool result by the tool of the call the core handed out (the market price T2, the calculator none), the system prompt none. The UI still tags its messages, for its own checks of which cards to withhold and whether to offer the price tool.

## Why this changed

A probe of main 0bfeb62 showed that a view plugin which labels holdings instructions and sends one T2 message gets a request whose tiers are T2 alone, so the holdings reach a model allowed for public data only (finding S2 of two code reviews). The old statement let the plugin's tags decide; the design session's reason for an untiered fixed text, that a T0-only route must keep answering, still holds and is kept by placing each piece in the core.

## Source

> **[D-231]** ... It sets each piece's tier from where the piece came, never from a caller's label (D-206) ...

docs/DESIGN.md, D-231; REQ-models-market-price-tier (D-226#1).
