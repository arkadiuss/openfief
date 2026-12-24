---
title: The core sets each piece's tier from where the piece came, never from a caller's label (D-206).
status: open
firmness: firm
required_evidence: asserted
semantic_text: The core sets each piece's tier from where the piece came, never from a caller's label (D-206).
text_ref: design-decisions:D-231#3
origin:
  kind: import
  ref: design-decisions:D-231#3
  recorded_at: '2026-11-27T12:00:00.000Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 0ba87fd0fd406a1afc4169c524c98c95729c4c2275eb84f99ae9c86f852741bd
semantic_inventory:
  - claim_key: CLAIM-7E18F05B21D0E33A
    claim_text: The core sets each piece's tier from where the piece came, never from a caller's label (D-206)
    role: descriptive
    status: missing
    span:
      start: 0
      end: 94
logic_claims:
  - CLAIM-7E18F05B21D0E33A
id: REQ-decision-d231-3-tier-from-provenance-never-a-label
type: req
---
The core sets each piece's tier from where the piece came, never from a caller's label (D-206).

## Context

Author decision D-231 (2026-11-27), imported from docs/DESIGN.md: every model conversation runs in the core, so that a tier is set by the component that fetched the data. Built with A1 (2026-12-23) for the Ask box, in internal/ask: the core places each piece as it adds it: its own instructions and fixed texts none, the person's question and the tab's earlier turns T0, a tool's result the tier of what the tool reads, and T1 while opinions are on. No label crosses the contract. Left open: an earlier turn the tab sends back may quote a thesis (T1) or a market price (T2) the box showed before, and it is T0 as the person's words are.

## Source

> **[D-231]** Every model conversation runs in the core. The core assembles what a model sees: the role's instructions, the person's own words, and the results of the tools it ran under the caller's grants (D-209). It sets each piece's tier from where the piece came, never from a caller's label (D-206), enforces the role's limits (D-208) and calls the model router, which no plugin reaches. A view plugin sends the question, with the tab's conversation for the Ask box (D-224), and renders the answer; only the built-in UI may ask the Ask box's model.

docs/DESIGN.md, D-231.
