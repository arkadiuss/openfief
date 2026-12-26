---
title: An intent names its instrument as OpenFief knows it
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-242
semantic_text: An intent for an instrument that is neither on its fief's allow-list, by its ISIN and its symbol both, nor held by the fief is rejected and stored with the ISIN in the place of the symbol; an intent for a listed instrument whose symbol isn't one the owner's market data has for the ISIN is refused and stored nowhere.
rationale: The owner approves an order, or places it by hand, under the symbol it names, and an agent could write a message to the owner or another company's ticker there. The market data isn't asked about an instrument the fief may not trade, so nobody but the agent vouches for that symbol. A list can come from an agent's thesis, so a listed name is checked against market data too. An instrument the market data knows no symbol for is refused as well, and the refusal says so.
origin:
  kind: agent
  ref: Coordinator session's brief to merge the order gateway's audit with the fiefs' rules, 2026-12-25
  recorded_at: '2026-12-25T19:49:02.438Z'
semantic_inventory:
  - claim_key: CLAIM-E8009374762C9A32
    claim_text: An intent for an instrument that is neither on its fief's allow-list, by its ISIN and its symbol both, nor held by the fief is rejected and stored with the ISIN in the place of the symbol
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 187
    subjects:
      - execution.intent_instrument_name
  - claim_key: CLAIM-EC496045BE854081
    claim_text: an intent for a listed instrument whose symbol isn't one the owner's market data has for the ISIN is refused and stored nowhere
    role: descriptive
    status: missing
    span:
      start: 189
      end: 316
    subjects:
      - execution.intent_instrument_name
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 535109348df84e5f91653059e1ce5eb611b779059c2fe6da48c24ced4e2d14d4
logic_claims:
  - CLAIM-E8009374762C9A32
  - CLAIM-EC496045BE854081
id: REQ-execution-instrument-named-as-known
type: req
---
An intent for an instrument that is neither on its fief's allow-list, by its ISIN and its symbol both, nor held by the fief is rejected and stored with the ISIN in the place of the symbol; an intent for a listed instrument whose symbol isn't one the owner's market data has for the ISIN is refused and stored nowhere.

## Context

The owner approves an order, or places it by hand, under the symbol it names, and an agent could write a message to the owner or another company's ticker there. The market data isn't asked about an instrument the fief may not trade, so nobody but the agent vouches for that symbol. A list can come from an agent's thesis, so a listed name is checked against market data too. An instrument the market data knows no symbol for is refused as well, and the refusal says so.

## Source

> The pre-trade rules are a fixed set of rule types that ship with OpenFief as pure Go functions over the intent, the fief and the latest prices: instrument allow-lists

docs/DESIGN.md, D-242, with the coordinator session's findings of 2026-12-25.