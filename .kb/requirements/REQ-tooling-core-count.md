---
title: CI shows the composition root's two counts
status: open
firmness: exploratory
tags:
  - tooling
  - architecture
semantic_text: CI shows, for cmd/core, its lines outside tests and its functions with three or more branches or loops, error checks aside, with no ceiling on either.
rationale: 'The count of branching functions should fall as decisions leave the composition root. Exploratory: what counts as a branch is the implementation''s reading, for the author to confirm or change.'
origin:
  kind: agent
  ref: 'docs/dev/code-organization.md, "The composition root": the author''s decision on what cmd/core holds'
  recorded_at: '2027-01-01T19:22:14.000Z'
semantic_inventory:
  - claim_key: CLAIM-EF1D61C4A8CB114B
    claim_text: CI shows, for cmd/core, its lines outside tests and its functions with three or more branches or loops, error checks aside, with no ceiling on either
    role: descriptive
    status: missing
    span:
      start: 0
      end: 149
    subjects:
      - tooling.core_count
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 67f4660613287b58b55b8969a063a9b63a719f1c143ad5893e8cda774658ee9e
logic_claims:
  - CLAIM-EF1D61C4A8CB114B
id: REQ-tooling-core-count
type: req
---
CI shows, for cmd/core, its lines outside tests and its functions with three or more branches or loops, error checks aside, with no ceiling on either.

## Context

The count of branching functions should fall as decisions leave the composition root. Exploratory: what counts as a branch is the implementation's reading, for the author to confirm or change.

## Source

docs/dev/code-organization.md, "The composition root": the author's decision on what cmd/core holds.