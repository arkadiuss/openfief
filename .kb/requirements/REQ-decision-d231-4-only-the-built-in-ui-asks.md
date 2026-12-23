---
title: Only the built-in UI may ask the Ask box's model.
status: open
firmness: firm
required_evidence: asserted
semantic_text: Only the built-in UI may ask the Ask box's model.
text_ref: design-decisions:D-231#4
origin:
  kind: import
  ref: design-decisions:D-231#4
  recorded_at: '2026-11-27T12:00:00.000Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 651c7632093ef26be15898036bfcb6141e43922e6a526da787f7e5ee59c8c357
semantic_inventory:
  - claim_key: CLAIM-12A938DD9246B682
    claim_text: Only the built-in UI may ask the Ask box's model
    role: normative
    status: missing
    span:
      start: 0
      end: 48
    subjects:
      - ask_box.model_callers
logic_claims:
  - CLAIM-12A938DD9246B682
id: REQ-decision-d231-4-only-the-built-in-ui-asks
type: req
---
Only the built-in UI may ask the Ask box's model.

## Context

Author decision D-231 (2026-11-27), imported from docs/DESIGN.md: every model conversation runs in the core, so that a tier is set by the component that fetched the data. Built for alpha.2: the core serves AskModelService only to the view plugin whose grant approves a browser path, the built-in UI (as the check of view plugins without a grant exempts it); any other view plugin's call is PERMISSION_DENIED.

## Source

> **[D-231]** Every model conversation runs in the core. The core assembles what a model sees: the role's instructions, the person's own words, and the results of the tools it ran under the caller's grants (D-209). It sets each piece's tier from where the piece came, never from a caller's label (D-206), enforces the role's limits (D-208) and calls the model router, which no plugin reaches. A view plugin sends the question, with the tab's conversation for the Ask box (D-224), and renders the answer; only the built-in UI may ask the Ask box's model.

docs/DESIGN.md, D-231.
