---
title: The core calls the model router, which no plugin reaches.
status: open
firmness: firm
required_evidence: asserted
semantic_text: The core calls the model router, which no plugin reaches.
text_ref: design-decisions:D-231#3
origin:
  kind: import
  ref: design-decisions:D-231#3
  recorded_at: '2026-11-27T12:00:00.000Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ab63c92ce2e6f55393efeb5418a7936cdcf58b7b14b72b2a1f6355bc7d6bcaea
semantic_inventory:
  - claim_key: CLAIM-7727EC7F05983B46
    claim_text: The core calls the model router, which no plugin reaches
    role: descriptive
    status: missing
    span:
      start: 0
      end: 56
logic_claims:
  - CLAIM-7727EC7F05983B46
id: REQ-decision-d231-3-no-plugin-reaches-the-router
type: req
---
The core calls the model router, which no plugin reaches.

## Context

Author decision D-231 (2026-11-27), imported from docs/DESIGN.md: every model conversation runs in the core, so that a tier is set by the component that fetched the data. Not built yet: it lands with A1, after the 2026.11.0-alpha.2 tag, when the Ask box's tool loop moves from the built-in UI into the core. Until then the UI runs the loop and assembles the messages, and no code implements this requirement. For alpha.2 the router is reached by the built-in UI alone, through AskModelService (REQ-decision-d231-4-only-the-built-in-ui-asks), and by the core's own maintainer.

## Source

> **[D-231]** Every model conversation runs in the core. The core assembles what a model sees: the role's instructions, the person's own words, and the results of the tools it ran under the caller's grants (D-209). It sets each piece's tier from where the piece came, never from a caller's label (D-206), enforces the role's limits (D-208) and calls the model router, which no plugin reaches. A view plugin sends the question, with the tab's conversation for the Ask box (D-224), and renders the answer; only the built-in UI may ask the Ask box's model.

docs/DESIGN.md, D-231.
