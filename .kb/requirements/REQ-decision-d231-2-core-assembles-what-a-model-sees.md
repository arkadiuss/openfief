---
title: 'The core assembles what a model sees: the role''s instructions, the person''s own words, and the results of the tools it ran under the caller''s grants (D-209).'
status: open
firmness: firm
required_evidence: asserted
semantic_text: 'The core assembles what a model sees: the role''s instructions, the person''s own words, and the results of the tools it ran under the caller''s grants (D-209).'
text_ref: design-decisions:D-231#2
origin:
  kind: import
  ref: design-decisions:D-231#2
  recorded_at: '2026-11-27T12:00:00.000Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4842979db684934bf135dbd1c094a113064e34f3073a5125d5dc47bc26318918
semantic_inventory:
  - claim_key: CLAIM-5F6CD61B2AC48492
    claim_text: 'The core assembles what a model sees: the role''s instructions, the person''s own words, and the results of the tools it ran under the caller''s grants (D-209)'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 156
logic_claims:
  - CLAIM-5F6CD61B2AC48492
id: REQ-decision-d231-2-core-assembles-what-a-model-sees
type: req
---
The core assembles what a model sees: the role's instructions, the person's own words, and the results of the tools it ran under the caller's grants (D-209).

## Context

Author decision D-231 (2026-11-27), imported from docs/DESIGN.md: every model conversation runs in the core, so that a tier is set by the component that fetched the data. Built with A1 (2026-12-23) for the Ask box, in internal/ask: the core writes the role's instructions, quotes the person's question and the tab's earlier turns as their own words, and runs the tools over its read API with the asking person's session, so their grants limit what the model sees. The contract has no field for a message, a tool's result or an instruction.

## Source

> **[D-231]** Every model conversation runs in the core. The core assembles what a model sees: the role's instructions, the person's own words, and the results of the tools it ran under the caller's grants (D-209). It sets each piece's tier from where the piece came, never from a caller's label (D-206), enforces the role's limits (D-208) and calls the model router, which no plugin reaches. A view plugin sends the question, with the tab's conversation for the Ask box (D-224), and renders the answer; only the built-in UI may ask the Ask box's model.

docs/DESIGN.md, D-231.
