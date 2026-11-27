---
title: A view plugin sends the question, with the tab's conversation for the Ask box (D-224), and renders the answer.
status: open
firmness: firm
required_evidence: asserted
semantic_text: A view plugin sends the question, with the tab's conversation for the Ask box (D-224), and renders the answer.
text_ref: design-decisions:D-231#4
origin:
  kind: import
  ref: design-decisions:D-231#4
  recorded_at: '2026-11-27T12:00:00.000Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5ebc928d835b41b24fc2d17bf1c27037c0b8e6289693fed36d5ac179399a611d
semantic_inventory:
  - claim_key: CLAIM-82C8F0280193A115
    claim_text: A view plugin sends the question, with the tab's conversation for the Ask box (D-224), and renders the answer
    role: descriptive
    status: missing
    span:
      start: 0
      end: 109
logic_claims:
  - CLAIM-82C8F0280193A115
id: REQ-decision-d231-4-view-plugin-sends-and-renders
type: req
---
A view plugin sends the question, with the tab's conversation for the Ask box (D-224), and renders the answer.

## Context

Author decision D-231 (2026-11-27), imported from docs/DESIGN.md: every model conversation runs in the core, so that a tier is set by the component that fetched the data. Not built yet: it lands with A1, after the 2026.11.0-alpha.2 tag, when the Ask box's tool loop moves from the built-in UI into the core. Until then the UI runs the loop and assembles the messages, and no code implements this requirement.

## Source

> **[D-231]** Every model conversation runs in the core. The core assembles what a model sees: the role's instructions, the person's own words, and the results of the tools it ran under the caller's grants (D-209). It sets each piece's tier from where the piece came, never from a caller's label (D-206), enforces the role's limits (D-208) and calls the model router, which no plugin reaches. A view plugin sends the question, with the tab's conversation for the Ask box (D-224), and renders the answer; only the built-in UI may ask the Ask box's model.

docs/DESIGN.md, D-231.
