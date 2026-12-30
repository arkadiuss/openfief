---
title: A demo load that broke off is started over, never continued
status: open
firmness: exploratory
tags:
  - demo
  - decision:D-161
semantic_text: The demo loader must note in the demo marker that a load is complete once the whole dataset is in, and must empty and load again a demo whose marker says that its load isn't complete. A marker that says nothing of it must count as complete. The loader must hold the demo's lock until it ends.
rationale: 'A load that broke off on one day looked, on the next, like a loaded demo that only lacks the prices since, so the demo stayed empty while the loader reported success. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-161, D-209 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's review of the demo's reseed, 2026-12-30
  recorded_at: '2026-12-30T17:26:41.000Z'
semantic_inventory:
  - claim_key: CLAIM-E5708C03A47A74D2
    claim_text: The demo loader must note in the demo marker that a load is complete once the whole dataset is in, and must empty and load again a demo whose marker says that its load isn't complete
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 182
    subjects:
      - demo.interrupted_load
  - claim_key: CLAIM-131A9BA6E3347272
    claim_text: A marker that says nothing of it must count as complete
    role: normative
    status: ontology_gap
    span:
      start: 184
      end: 239
    subjects:
      - demo.interrupted_load
  - claim_key: CLAIM-36C854AACE811583
    claim_text: The loader must hold the demo's lock until it ends
    role: normative
    status: ontology_gap
    span:
      start: 241
      end: 291
    subjects:
      - demo.interrupted_load
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7d7ff80a3444a1557cb3afd202d91ac48b9fe8041b4f50b44a9c084b88b879f7
logic_claims:
  - CLAIM-E5708C03A47A74D2
  - CLAIM-131A9BA6E3347272
  - CLAIM-36C854AACE811583
id: REQ-demo-broken-load-starts-over
type: req
---
The demo loader must note in the demo marker that a load is complete once the whole dataset is in, and must empty and load again a demo whose marker says that its load isn't complete. A marker that says nothing of it must count as complete. The loader must hold the demo's lock until it ends.

## Context

A load that broke off on one day looked, on the next, like a loaded demo that only lacks the prices since, so the demo stayed empty while the loader reported success. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-161, D-209 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's review of the demo's reseed, 2026-12-30.