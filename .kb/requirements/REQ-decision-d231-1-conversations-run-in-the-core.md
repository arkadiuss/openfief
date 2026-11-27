---
title: Every model conversation runs in the core.
status: open
firmness: firm
required_evidence: asserted
semantic_text: Every model conversation runs in the core.
text_ref: design-decisions:D-231#1
origin:
  kind: import
  ref: design-decisions:D-231#1
  recorded_at: '2026-11-27T12:00:00.000Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 911da58aa3250ba2a28b78f5ed63522803505f2c274ed22486b4943f821e9484
semantic_inventory:
  - claim_key: CLAIM-2B66D944172D27F5
    claim_text: Every model conversation runs in the core
    role: descriptive
    status: missing
    span:
      start: 0
      end: 41
logic_claims:
  - CLAIM-2B66D944172D27F5
id: REQ-decision-d231-1-conversations-run-in-the-core
type: req
---
Every model conversation runs in the core.

## Context

Author decision D-231 (2026-11-27), imported from docs/DESIGN.md: every model conversation runs in the core, so that a tier is set by the component that fetched the data. Not built yet: it lands with A1, after the 2026.11.0-alpha.2 tag, when the Ask box's tool loop moves from the built-in UI into the core. Until then the UI runs the loop and assembles the messages, and no code implements this requirement.

## Source

> **[D-231]** Every model conversation runs in the core. The core assembles what a model sees: the role's instructions, the person's own words, and the results of the tools it ran under the caller's grants (D-209). It sets each piece's tier from where the piece came, never from a caller's label (D-206), enforces the role's limits (D-208) and calls the model router, which no plugin reaches. A view plugin sends the question, with the tab's conversation for the Ask box (D-224), and renders the answer; only the built-in UI may ask the Ask box's model.

docs/DESIGN.md, D-231.
