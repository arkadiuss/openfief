---
title: A running core puts its own schema back when SpiceDB holds another
status: open
firmness: exploratory
tags:
  - identity
  - core
  - decision:D-164
semantic_text: Each reconcile of the authorization model must write the core's schema again when SpiceDB holds another or none, and must not write it otherwise.
rationale: An older schema can take every relationship and still decide otherwise, so no failure would show it. SpiceDB gives the schema back in a text of its own, so it is asked to compare the two itself.
origin:
  kind: agent
  ref: The security review's findings H-1 to H-4, 2026-12-25
  recorded_at: '2026-12-25T04:20:49.707Z'
semantic_inventory:
  - claim_key: CLAIM-6817DBE9B1C4FB4B
    claim_text: Each reconcile of the authorization model must write the core's schema again when SpiceDB holds another or none, and must not write it otherwise
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 144
    subjects:
      - identity.model_replaced
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 26cae6c21f4ce4ab0fe0c9154ea9d06976a9a2724aede4d0b8a227263bbbbcd9
logic_claims:
  - CLAIM-6817DBE9B1C4FB4B
id: REQ-identity-schema-restored
type: req
---
Each reconcile of the authorization model must write the core's schema again when SpiceDB holds another or none, and must not write it otherwise.

## Context

An older schema can take every relationship and still decide otherwise, so no failure would show it. SpiceDB gives the schema back in a text of its own, so it is asked to compare the two itself.

## Source

The security review of the placements' fix (30398b29), findings H-1 to H-4, relayed by the coordinator session, 2026-12-25, on D-164 and D-209, docs/DESIGN.md.