---
title: A running core puts its own schema back when SpiceDB holds another
status: open
firmness: exploratory
tags:
  - identity
  - core
  - decision:D-164
semantic_text: Each reconcile of the authorization model must write the core's schema again when SpiceDB holds another or none, and must not write it otherwise.
rationale: An older schema can take every relationship and still decide otherwise, so no failure would show it. SpiceDB gives the schema back in a text of its own, so what it holds is compared with what it gave back right after the core's own write.
origin:
  kind: agent
  ref: The security review's findings G-2 to G-5 and the race of placements, 2026-12-25
  recorded_at: '2026-12-25T02:53:24.141Z'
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

An older schema can take every relationship and still decide otherwise, so no failure would show it. SpiceDB gives the schema back in a text of its own, so what it holds is compared with what it gave back right after the core's own write.

## Source

The security review of the grants' fix and its author's own check of the writers, relayed by the coordinator session, 2026-12-25, on D-164 and D-209, docs/DESIGN.md.