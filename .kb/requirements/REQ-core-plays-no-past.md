---
title: A released core has no program that plays the demo's history
status: open
firmness: exploratory
tags:
  - core
  - demo
  - decision:D-300
semantic_text: The released build of the core must have no program that plays a past, must set the clock of a past nowhere, and must have neither a software passkey nor the scripted agent's script linked in.
rationale: 'D-300 allows the clock only to the seed run. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decision D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T14:00:50.000Z'
semantic_inventory:
  - claim_key: CLAIM-83073BD284C2080E
    claim_text: The released build of the core must have no program that plays a past, must set the clock of a past nowhere, and must have neither a software passkey nor the scripted agent's script linked in
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 191
    subjects:
      - core.released_build
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 821b095e0d45a9ac7d904b7fc71e1e8d7b8763a2f23d8ce91850a1232f26e9a8
logic_claims:
  - CLAIM-83073BD284C2080E
id: REQ-core-plays-no-past
type: req
---
The released build of the core must have no program that plays a past, must set the clock of a past nowhere, and must have neither a software passkey nor the scripted agent's script linked in.

## Context

D-300 allows the clock only to the seed run. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decision D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30.