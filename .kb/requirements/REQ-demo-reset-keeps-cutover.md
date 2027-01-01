---
title: A demo reset leaves the grants' cutover noted as done
status: open
firmness: exploratory
tags:
  - demo
  - identity
  - decision:D-209
  - decision:D-161
semantic_text: A reset of the demo that creates the tables of the identity schema again must note there that the grants' cutover is done.
rationale: 'The core gives every script token without a grant the household''s once, at its first start. After a reset under a running core, its next start would give it to a token that was issued without one. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-161, D-209 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's review of the demo's reseed, 2026-12-30
  recorded_at: '2026-12-30T17:26:41.000Z'
semantic_inventory:
  - claim_key: CLAIM-AB05D12ED93AA615
    claim_text: A reset of the demo that creates the tables of the identity schema again must note there that the grants' cutover is done
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 121
    subjects:
      - demo.once_written_state
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 211dfde7cae218070b1ae44c037a3a9785fa7bd07ca5622684bdc1d516e0957d
logic_claims:
  - CLAIM-AB05D12ED93AA615
id: REQ-demo-reset-keeps-cutover
type: req
---
A reset of the demo that creates the tables of the identity schema again must note there that the grants' cutover is done.

## Context

The core gives every script token without a grant the household's once, at its first start. After a reset under a running core, its next start would give it to a token that was issued without one. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-161, D-209 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's review of the demo's reseed, 2026-12-30.