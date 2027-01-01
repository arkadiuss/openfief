---
title: A demo's visitors have one account's theses by a grant, on a demo alone
status: open
firmness: exploratory
tags:
  - identity
  - demo
  - agents
  - decision:D-297
  - decision:D-300
semantic_text: A thesis grant to a demo's visitors must name all of them together and one account, must be refused on a database without the demo marker and give nothing there when it is stored, must be recorded in the audit log like any thesis grant, and must leave no demo session a thesis once it ends.
rationale: 'D-300 has a visitor read the fief''s thesis and its agent''s reviews beside its numbers, and D-297 has no exception for a demo. The marker keeps the holder out of a real install. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-297 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's thesis grant, 2026-12-30
  recorded_at: '2026-12-31T11:34:26.000Z'
semantic_inventory:
  - claim_key: CLAIM-BD9067E1A5E4D4DA
    claim_text: A thesis grant to a demo's visitors must name all of them together
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 66
    subjects:
      - identity.demo_thesis_grant
  - claim_key: CLAIM-6282F43E78517440
    claim_text: one account, must be refused on a database without the demo marker
    role: normative
    status: ontology_gap
    span:
      start: 71
      end: 137
    subjects:
      - identity.demo_thesis_grant
  - claim_key: CLAIM-1B44A08F65E17E83
    claim_text: give nothing there when it is stored, must be recorded in the audit log like any thesis grant, and must leave no demo session a thesis once it ends
    role: normative
    status: ontology_gap
    span:
      start: 142
      end: 289
    subjects:
      - identity.demo_thesis_grant
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6ec9f2be0f32bd80bd37e35ece1d4bf51115c94f559f8366dd972ccb43ee2442
logic_claims:
  - CLAIM-BD9067E1A5E4D4DA
  - CLAIM-6282F43E78517440
  - CLAIM-1B44A08F65E17E83
id: REQ-identity-demo-thesis-grant
type: req
---
A thesis grant to a demo's visitors must name all of them together and one account, must be refused on a database without the demo marker and give nothing there when it is stored, must be recorded in the audit log like any thesis grant, and must leave no demo session a thesis once it ends.

## Context

D-300 has a visitor read the fief's thesis and its agent's reviews beside its numbers, and D-297 has no exception for a demo. The marker keeps the holder out of a real install. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-297 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's thesis grant, 2026-12-30.