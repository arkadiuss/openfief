---
title: A demo's trading waits until its past is complete
status: open
firmness: exploratory
tags:
  - core
  - decision:D-68
  - decision:D-300
semantic_text: In a demo the trading's loops must run and an agent be woken only while the demo marker is there and doesn't say that its past is incomplete, and any other core must not wait.
rationale: 'The seed run plays a year through the same gateway, and two that work on one fief at different times would spoil what it plays (D-300). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-68 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's request for the demo's seed run, 2026-12-27
  recorded_at: '2026-12-27T05:33:38.000Z'
semantic_inventory:
  - claim_key: CLAIM-C264ADE726054994
    claim_text: In a demo the trading's loops must run and an agent be woken only while the demo marker is there and doesn't say that its past is incomplete, and any other core must not wait
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 174
    subjects:
      - core.demo_replay_gate
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 759362aa021f528f8bf6011092b44e70c7462ebf0cb8740f2c90fd196e13f1da
logic_claims:
  - CLAIM-C264ADE726054994
id: REQ-core-demo-past-awaited
type: req
---
In a demo the trading's loops must run and an agent be woken only while the demo marker is there and doesn't say that its past is incomplete, and any other core must not wait.

## Context

The seed run plays a year through the same gateway, and two that work on one fief at different times would spoil what it plays (D-300). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-68 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's request for the demo's seed run, 2026-12-27.