---
title: The core's only trading connection is the simulated broker's, which opens only on a demo's database
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-68
  - decision:D-300
semantic_text: The core's only trading connection is the simulated broker's, for the demo's account for agents; it opens only on a database that carries the demo's marker, and until then every question to it fails and the next one tries again.
rationale: 'The demo may be loaded after the core has started, and a simulated broker must never hold the account of an install''s owner. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-68, D-212, D-248, D-250, D-263 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-26
  recorded_at: '2026-12-26T01:07:28.000Z'
semantic_inventory:
  - claim_key: CLAIM-1273FFD133B1D60E
    claim_text: The core's only trading connection is the simulated broker's, for the demo's account for agents
    role: descriptive
    status: missing
    span:
      start: 0
      end: 95
    subjects:
      - core.simulated_connection
  - claim_key: CLAIM-A6F8F695F00D5876
    claim_text: it opens only on a database that carries the demo's marker, and until then every question to it fails and the next one tries again
    role: descriptive
    status: missing
    span:
      start: 97
      end: 227
    subjects:
      - core.simulated_connection
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a468f95b07dd00e7f6882ee20040acab72015fd90c3f39481799a0f84eb6c539
logic_claims:
  - CLAIM-1273FFD133B1D60E
  - CLAIM-A6F8F695F00D5876
id: REQ-core-simulated-connection
type: req
---
The core's only trading connection is the simulated broker's, for the demo's account for agents; it opens only on a database that carries the demo's marker, and until then every question to it fails and the next one tries again.

## Context

The demo may be loaded after the core has started, and a simulated broker must never hold the account of an install's owner. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-68, D-212, D-248, D-250, D-263 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on joining the fiefs' parts, 2026-12-26.