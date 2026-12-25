---
title: The architecture tests must fail when a file that isn't a test imports the broker whose fills and faults a test scripts
status: open
firmness: exploratory
tags:
  - tooling
  - decision:D-233
semantic_text: The architecture tests must fail when a file that isn't a test imports the broker whose fills and faults a test scripts.
rationale: That broker forgets everything when the program stops, and the product has its own simulated broker.
origin:
  kind: agent
  ref: Author decisions D-18, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the product's simulated broker, 2026-12-25
  recorded_at: '2026-12-25T00:58:53.070Z'
semantic_inventory:
  - claim_key: CLAIM-92B6DC4E68EFAE69
    claim_text: The architecture tests must fail when a file that isn't a test imports the broker whose fills and faults a test scripts
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 119
    subjects:
      - tooling.test_broker
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a7e2ba7c9637e84c5286cd09a74e88306a5ea0bbd308dd5c4cb0f65ce6db22e9
logic_claims:
  - CLAIM-92B6DC4E68EFAE69
id: REQ-tooling-archtest-test-broker
type: req
---
The architecture tests must fail when a file that isn't a test imports the broker whose fills and faults a test scripts.

## Context

That broker forgets everything when the program stops, and the product has its own simulated broker. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-18, D-68, D-161, D-233 and D-263 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the product's simulated broker, 2026-12-25.