---
title: The core enforces the role's limits (D-208).
status: open
firmness: firm
required_evidence: asserted
semantic_text: The core enforces the role's limits (D-208).
text_ref: design-decisions:D-231#3
origin:
  kind: import
  ref: design-decisions:D-231#3
  recorded_at: '2026-11-27T12:00:00.000Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 3ee4a33fd4864ee3a3c85fb245b033d781128d87aa48c9b8984fdc3e01e1be18
semantic_inventory:
  - claim_key: CLAIM-BA3285A9AFE17430
    claim_text: The core enforces the role's limits (D-208)
    role: descriptive
    status: missing
    span:
      start: 0
      end: 43
logic_claims:
  - CLAIM-BA3285A9AFE17430
id: REQ-decision-d231-3-core-enforces-the-roles-limits
type: req
---
The core enforces the role's limits (D-208).

## Context

Author decision D-231 (2026-11-27), imported from docs/DESIGN.md: every model conversation runs in the core, so that a tier is set by the component that fetched the data. Built for the Ask box for alpha.2: each question has an admission ticket the core issues (AdmitAskQuestion), bound to the session and short-lived, and every GenerateAsk of the question is counted against it, its model calls, rounds that offer tools, tool calls and output tokens, with its output limit set by the core and its time bounded by the ticket, whatever the plugin declares. The plugin's own limits stay; the core's are the authority.

## Source

> **[D-231]** Every model conversation runs in the core. The core assembles what a model sees: the role's instructions, the person's own words, and the results of the tools it ran under the caller's grants (D-209). It sets each piece's tier from where the piece came, never from a caller's label (D-206), enforces the role's limits (D-208) and calls the model router, which no plugin reaches. A view plugin sends the question, with the tab's conversation for the Ask box (D-224), and renders the answer; only the built-in UI may ask the Ask box's model.

docs/DESIGN.md, D-231.
