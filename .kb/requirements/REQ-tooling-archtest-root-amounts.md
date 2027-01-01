---
title: No amounts worked in the composition root
status: open
firmness: exploratory
tags:
  - tooling
  - architecture
semantic_text: The architecture tests fail for code in cmd/core, tests and the demo's files aside, that computes with or compares money, quantities or decimals, unless a list names the function and what it does.
rationale: 'The composition root decides nothing, and the test keeps the count of what it still holds from rising. Exploratory: it records how the implementation reads the decision, for the author to confirm or change.'
origin:
  kind: agent
  ref: 'docs/dev/code-organization.md, "The composition root": the author''s decision on what cmd/core holds'
  recorded_at: '2027-01-01T18:20:25.000Z'
semantic_inventory:
  - claim_key: CLAIM-71053BCEB864A0FB
    claim_text: The architecture tests fail for code in cmd/core, tests and the demo's files aside, that computes with or compares money, quantities or decimals, unless a list names the function and what it does
    role: exception
    status: ontology_gap
    span:
      start: 0
      end: 195
    subjects:
      - tooling.archtest_root_amounts
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 794a71da7de340e7b944809aa4db7e957818eb44333309ca9af6adeb3d468d44
logic_claims:
  - CLAIM-71053BCEB864A0FB
id: REQ-tooling-archtest-root-amounts
type: req
---
The architecture tests fail for code in cmd/core, tests and the demo's files aside, that computes with or compares money, quantities or decimals, unless a list names the function and what it does.

## Context

The composition root decides nothing, and the test keeps the count of what it still holds from rising. Exploratory: it records how the implementation reads the decision, for the author to confirm or change.

## Source

docs/dev/code-organization.md, "The composition root": the author's decision on what cmd/core holds.