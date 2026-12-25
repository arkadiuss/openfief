---
title: An intent names its instrument as OpenFief knows it
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-242
semantic_text: An intent that names its instrument by a symbol OpenFief doesn't know for the ISIN is refused and stored nowhere.
rationale: The allow-list compares ISINs alone. An agent could send an allowed ISIN with a message to the owner or another company's ticker as its symbol, and the owner would approve the order, or place it by hand, under that name. An instrument OpenFief knows no symbol for is refused too, and the refusal says so.
origin:
  kind: agent
  ref: Coordinator session's findings from the review of the order gateway's audit and bounds, 2026-12-25
  recorded_at: '2026-12-25T17:00:25.542Z'
semantic_inventory:
  - claim_key: CLAIM-45EE7815E07296A9
    claim_text: An intent that names its instrument by a symbol OpenFief doesn't know for the ISIN is refused and stored nowhere
    role: descriptive
    status: missing
    span:
      start: 0
      end: 112
    subjects:
      - execution.intent_instrument_name
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5169fa08304c56b525caf8ed0dd09f0d45b2c57602409bb3b5faa5c30bc94940
logic_claims:
  - CLAIM-45EE7815E07296A9
id: REQ-execution-instrument-named-as-known
type: req
---
An intent that names its instrument by a symbol OpenFief doesn't know for the ISIN is refused and stored nowhere.

## Context

The allow-list compares ISINs alone. An agent could send an allowed ISIN with a message to the owner or another company's ticker as its symbol, and the owner would approve the order, or place it by hand, under that name. An instrument OpenFief knows no symbol for is refused too, and the refusal says so.

## Source

> The pre-trade rules are a fixed set of rule types that ship with OpenFief as pure Go functions over the intent, the fief and the latest prices: instrument allow-lists

docs/DESIGN.md, D-242, with the coordinator session's findings of 2026-12-25.