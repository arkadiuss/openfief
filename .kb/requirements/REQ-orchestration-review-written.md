---
title: The agent alone writes its review and is handed it next
status: open
firmness: exploratory
tags:
  - orchestration
  - decision:D-298
  - decision:D-307
semantic_text: Only a fief's own agent in its own open wake must be able to write the review of that wake, and the next wake of the same install must be handed the latest one it wrote.
rationale: 'D-298 has the latest review be where the next wake starts, and D-307 has a reinstalled agent be another one. This requirement is exploratory: how the implementation reads them, for the author to confirm.'
origin:
  kind: agent
  ref: docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01
  recorded_at: '2027-01-01T17:28:07.000Z'
semantic_inventory:
  - claim_key: CLAIM-EBF7C4321A421A4A
    claim_text: Only a fief's own agent in its own open wake must be able to write the review of that wake
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 90
    subjects:
      - orchestration.review_writing
  - claim_key: CLAIM-BC6310C2118DC14E
    claim_text: the next wake of the same install must be handed the latest one it wrote
    role: normative
    status: ontology_gap
    span:
      start: 96
      end: 168
    subjects:
      - orchestration.review_writing
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e750ad7dd42da7219ca90a4284bd9baf7283d01ca865f62390bad0b3d81c01b0
logic_claims:
  - CLAIM-EBF7C4321A421A4A
  - CLAIM-BC6310C2118DC14E
id: REQ-orchestration-review-written
type: req
---
Only a fief's own agent in its own open wake must be able to write the review of that wake, and the next wake of the same install must be handed the latest one it wrote.

## Context

D-298 has the latest review be where the next wake starts, and D-307 has a reinstalled agent be another one. This requirement is exploratory: how the implementation reads them, for the author to confirm.

## Source

docs/DESIGN.md, D-298 and D-301, with the coordinator session's brief on agent reviews, 2027-01-01.