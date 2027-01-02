---
title: An intent keeps the wake it was first sent in
status: open
firmness: exploratory
tags:
  - execution
  - decision:D-298
semantic_text: An agent's intent must be stored with the wake it was first sent in, so that the reason of its order is the review of that wake.
rationale: 'D-298 has the owner read why the agent acted. This requirement is exploratory: how the implementation reads it, for the author to confirm.'
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01
  recorded_at: '2027-01-01T20:48:20.000Z'
semantic_inventory:
  - claim_key: CLAIM-399C252A81CCF3FA
    claim_text: An agent's intent must be stored with the wake it was first sent in, so that the reason of its order is the review of that wake
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 127
    subjects:
      - execution.intent_wake
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: caf5ade204b98f5939cb7213bc8274a7b8204a865aefc1ea7e8ab58e1e02d887
logic_claims:
  - CLAIM-399C252A81CCF3FA
id: REQ-execution-intent-wake
type: req
---
An agent's intent must be stored with the wake it was first sent in, so that the reason of its order is the review of that wake.

## Context

D-298 has the owner read why the agent acted. This requirement is exploratory: how the implementation reads it, for the author to confirm.

## Source

docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01.