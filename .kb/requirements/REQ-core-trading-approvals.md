---
title: Trading brings the owner's approvals with it
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-244
  - decision:D-276
  - decision:D-277
semantic_text: A core that trades must serve every kind of approval of agent trading, ask the owner for each order that waits for one, and refuse to start without them; one with trading off must serve none.
rationale: 'An order in approve-each mode would wait unseen for an owner nobody asks. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-244, D-276 and D-277 in section 4 of docs/DESIGN.md, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26
  recorded_at: '2026-12-26T16:26:29.000Z'
semantic_inventory:
  - claim_key: CLAIM-6DE93691E152E13A
    claim_text: A core that trades must serve every kind of approval of agent trading, ask the owner for each order that waits for one, and refuse to start without them
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 152
    subjects:
      - core.signature_desk
  - claim_key: CLAIM-71DD574A89E62117
    claim_text: one with trading off must serve none
    role: normative
    status: ontology_gap
    span:
      start: 154
      end: 190
    subjects:
      - core.signature_desk
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2f4c407d442183953b1d9dfd4345f0dc1816239843f4fc14d5759a00cef30d8a
logic_claims:
  - CLAIM-6DE93691E152E13A
  - CLAIM-71DD574A89E62117
id: REQ-core-trading-approvals
type: req
---
A core that trades must serve every kind of approval of agent trading, ask the owner for each order that waits for one, and refuse to start without them; one with trading off must serve none.

## Context

An order in approve-each mode would wait unseen for an owner nobody asks. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-244, D-276 and D-277 in section 4 of docs/DESIGN.md, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26.