---
title: The cash of an account at the simulated broker never goes below zero
status: open
firmness: exploratory
tags:
  - demo
  - decision:D-233
semantic_text: The cash of an account at the simulated broker never goes below zero; a working order holds the cash that it may take when it fills, which for a sale is what its units at the limit price don't bring of the fee; the simulated broker refuses an order that may take more cash than no working order holds; it refuses an order, a price and an account's terms with a number longer than 32 characters.
rationale: A cash account has no margin, and an account whose numbers can't be read back would stop for good.
origin:
  kind: agent
  ref: Author decisions D-18, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the product's simulated broker, 2026-12-25
  recorded_at: '2026-12-25T00:58:24.061Z'
semantic_inventory:
  - claim_key: CLAIM-9DDE3E093C2E0274
    claim_text: The cash of an account at the simulated broker never goes below zero
    role: descriptive
    status: missing
    span:
      start: 0
      end: 68
    subjects:
      - execution.simulated_broker_cash
  - claim_key: CLAIM-AE70F8A1CFC9CD7E
    claim_text: a working order holds the cash that it may take when it fills, which for a sale is what its units at the limit price don't bring of the fee
    role: normative
    status: ontology_gap
    span:
      start: 70
      end: 209
    subjects:
      - execution.simulated_broker_cash
  - claim_key: CLAIM-18CF61818488C296
    claim_text: the simulated broker refuses an order that may take more cash than no working order holds
    role: descriptive
    status: missing
    span:
      start: 211
      end: 300
    subjects:
      - execution.simulated_broker_cash
  - claim_key: CLAIM-30563EADA5308707
    claim_text: it refuses an order, a price and an account's terms with a number longer than 32 characters
    role: descriptive
    status: missing
    span:
      start: 302
      end: 393
    subjects:
      - execution.simulated_broker_cash
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4b6c5baaf7ed0b5b658c1cf60d0e80d8ac7f873e469456479e07958a6bc1012e
logic_claims:
  - CLAIM-9DDE3E093C2E0274
  - CLAIM-AE70F8A1CFC9CD7E
  - CLAIM-18CF61818488C296
  - CLAIM-30563EADA5308707
id: REQ-execution-simulated-broker-cash
type: req
---
The cash of an account at the simulated broker never goes below zero; a working order holds the cash that it may take when it fills, which for a sale is what its units at the limit price don't bring of the fee; the simulated broker refuses an order that may take more cash than no working order holds; it refuses an order, a price and an account's terms with a number longer than 32 characters.

## Context

A cash account has no margin, and an account whose numbers can't be read back would stop for good. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-18, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the product's simulated broker, 2026-12-25.