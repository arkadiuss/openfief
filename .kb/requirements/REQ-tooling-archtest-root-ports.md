---
title: No port answered in the composition root
status: open
firmness: exploratory
tags:
  - tooling
  - architecture
semantic_text: The architecture tests fail for a type in cmd/core, tests aside, that implements an interface a context's app package declares, unless a list names the type with every such interface.
rationale: 'The composition root decides nothing, and the test keeps the count of what it still holds from rising. Exploratory: it records how the implementation reads the decision, for the author to confirm or change.'
origin:
  kind: agent
  ref: 'docs/dev/code-organization.md, "The composition root": the author''s decision on what cmd/core holds'
  recorded_at: '2027-01-01T18:20:25.000Z'
semantic_inventory:
  - claim_key: CLAIM-41F08484F6512BA7
    claim_text: The architecture tests fail for a type in cmd/core, tests aside, that implements an interface a context's app package declares, unless a list names the type with every such interface
    role: exception
    status: ontology_gap
    span:
      start: 0
      end: 182
    subjects:
      - tooling.archtest_root_ports
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8621cf3a066ad98e328c3c6fc95f521b6e42659a87051abdd4875c8350323030
logic_claims:
  - CLAIM-41F08484F6512BA7
id: REQ-tooling-archtest-root-ports
type: req
---
The architecture tests fail for a type in cmd/core, tests aside, that implements an interface a context's app package declares, unless a list names the type with every such interface.

## Context

The composition root decides nothing, and the test keeps the count of what it still holds from rising. Exploratory: it records how the implementation reads the decision, for the author to confirm or change.

## Source

docs/dev/code-organization.md, "The composition root": the author's decision on what cmd/core holds.