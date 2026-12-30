---
title: A reset of the demo empties the core's schemas with the dataset's own
status: open
firmness: exploratory
tags:
  - demo
  - decision:D-68
  - decision:D-161
  - decision:D-300
semantic_text: A reset of the demo must empty every schema of the core with the dataset's own, and must create again those that the database had, and no other. It must keep River's schema.
rationale: 'What outlives the ledger it was made on names holdings that are gone, and the core that runs while the demo is reset migrates only when it starts. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-161 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T14:36:18.000Z'
semantic_inventory:
  - claim_key: CLAIM-20AD53BC461D8148
    claim_text: A reset of the demo must empty every schema of the core with the dataset's own, and must create again those that the database had, and no other
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 143
    subjects:
      - demo.trading_reset
  - claim_key: CLAIM-B4AA1E271A728333
    claim_text: It must keep River's schema
    role: normative
    status: ontology_gap
    span:
      start: 145
      end: 172
    subjects:
      - demo.trading_reset
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 22c24cfb54d47edc3bf4cb01f277b9f6557e8eb5c720d59a9c8487b610959024
logic_claims:
  - CLAIM-20AD53BC461D8148
  - CLAIM-B4AA1E271A728333
id: REQ-demo-reset-empties-agent-trading
type: req
---
A reset of the demo must empty every schema of the core with the dataset's own, and must create again those that the database had, and no other. It must keep River's schema.

## Context

What outlives the ledger it was made on names holdings that are gone, and the core that runs while the demo is reset migrates only when it starts. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-161 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30.