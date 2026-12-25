---
title: What a fief holds is sold under the name it was bought by
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-242
semantic_text: A fief's agent can name an instrument the fief holds by the symbol it was bought under, whatever symbols OpenFief knows for its ISIN since.
rationale: The symbol was checked when the fief bought it. A listing that was renamed must not keep the agent from selling.
origin:
  kind: agent
  ref: Coordinator session's findings from the review of the order gateway's audit and bounds, 2026-12-25
  recorded_at: '2026-12-25T17:00:31.341Z'
semantic_inventory:
  - claim_key: CLAIM-7909AEFEEC5F2DAD
    claim_text: A fief's agent can name an instrument the fief holds by the symbol it was bought under, whatever symbols OpenFief knows for its ISIN since
    role: descriptive
    status: missing
    span:
      start: 0
      end: 138
    subjects:
      - execution.held_instrument_name
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 3c4b49eddcce5dcfb89d4901ed40b4ea1cc0eb57261548087c520c302cbb639d
logic_claims:
  - CLAIM-7909AEFEEC5F2DAD
id: REQ-execution-held-instrument-sold-by-its-name
type: req
---
A fief's agent can name an instrument the fief holds by the symbol it was bought under, whatever symbols OpenFief knows for its ISIN since.

## Context

The symbol was checked when the fief bought it. A listing that was renamed must not keep the agent from selling.

## Source

> The pre-trade rules are a fixed set of rule types that ship with OpenFief as pure Go functions over the intent, the fief and the latest prices: instrument allow-lists

docs/DESIGN.md, D-242, with the coordinator session's findings of 2026-12-25.