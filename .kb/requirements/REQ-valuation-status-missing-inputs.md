---
title: The valuation status of an account must name each holding that lacks an input on the day after the valued-through date, with the input and, for an index reading, its index and month.
status: open
firmness: exploratory
tags:
  - read-api
semantic_text: The valuation status of an account must name each holding that lacks an input on the day after the valued-through date, with the input and, for an index reading, its index and month.
rationale: 'This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: 'The author''s report of 2026-12-29 on the first real deployment: the account page showed an old date and never said why; D-36 in docs/DESIGN.md'
  recorded_at: '2026-12-29T22:21:21.000Z'
semantic_inventory:
  - claim_key: CLAIM-BBB358C1CC6CE95D
    claim_text: The valuation status of an account must name each holding that lacks an input on the day after the valued-through date, with the input and, for an index reading, its index and month
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 181
    subjects:
      - valuation.missing_inputs
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4f7a7b17e781d4d4bee50d99e1aa5ab371166e48553e42711aa9191e24820292
logic_claims:
  - CLAIM-BBB358C1CC6CE95D
id: REQ-valuation-status-missing-inputs
type: req
---
The valuation status of an account must name each holding that lacks an input on the day after the valued-through date, with the input and, for an index reading, its index and month.

## Context

This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

The author's report of 2026-12-29 on the first real deployment: the account page showed an old date and never said why; D-36 in docs/DESIGN.md.