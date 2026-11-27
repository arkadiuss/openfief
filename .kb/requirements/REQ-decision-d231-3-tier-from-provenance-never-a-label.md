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

Author decision D-231 (2026-11-27), imported from docs/DESIGN.md: every model conversation runs in the core, so that a tier is set by the component that fetched the data. Built in part for alpha.2, before the conversation moves into the core: the Ask box's door (AskModelService.GenerateAsk) reads no tier a caller labels a message with, and holds every call to the tiers the core decides from where the call comes from, T0 and T2, and T1 when opinions are on for the asking session (modelrouter.AskTiers). Setting each piece's tier from its own provenance, piece by piece, needs the core to assemble the conversation (REQ-decision-d231-2), which is not built yet: it lands with A1, after the alpha.2 tag.

## Source

> **[D-231]** Every model conversation runs in the core. The core assembles what a model sees: the role's instructions, the person's own words, and the results of the tools it ran under the caller's grants (D-209). It sets each piece's tier from where the piece came, never from a caller's label (D-206), enforces the role's limits (D-208) and calls the model router, which no plugin reaches. A view plugin sends the question, with the tab's conversation for the Ask box (D-224), and renders the answer; only the built-in UI may ask the Ask box's model.

docs/DESIGN.md, D-231.
