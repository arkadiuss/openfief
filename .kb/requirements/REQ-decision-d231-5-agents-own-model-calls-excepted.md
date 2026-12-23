---
title: An agent plugin's own model calls are the exception to every model conversation running in the core (D-254).
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-231#5
origin:
  kind: import
  ref: design-decisions:D-231#5
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T12:00:00.000Z'
approved_by: author, 2026-12-23
rationale: The author chose that an agent may bring its own model, with a core-routed mode beside it, so an agent's conversation runs in its plugin.
semantic_text: An agent plugin's own model calls are the exception to every model conversation running in the core (D-254).
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d69d7d0cb85ef7d6811f1b47d108335f966a300394327bcca0704c836439768c
semantic_inventory:
  - claim_key: CLAIM-59293328D61924AF
    claim_text: An agent plugin's own model calls are the exception to every model conversation running in the core (D-254)
    role: descriptive
    status: missing
    span:
      start: 0
      end: 107
logic_claims:
  - CLAIM-59293328D61924AF
id: REQ-decision-d231-5-agents-own-model-calls-excepted
type: req
---
An agent plugin's own model calls are the exception to every model conversation running in the core (D-254).

## Context

The author chose that an agent may bring its own model, with a core-routed mode beside it, so an agent's conversation runs in its plugin.

## Source

> An agent plugin's own model calls are the exception, in either of its two modes (D-254).

docs/DESIGN.md, D-231.
