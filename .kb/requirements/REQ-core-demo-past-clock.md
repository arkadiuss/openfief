---
title: Only a played past has a clock of its own
status: open
firmness: exploratory
tags:
  - core
  - decision:D-300
semantic_text: The simulated broker must go by the clock of a past that is played when the trading is made with one, and by the database's otherwise; serve must never make it with one.
rationale: 'Orders of a past have to fill on its days, and a clock of the process'' own would let replicas disagree (D-300). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-68 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's request for the demo's seed run, 2026-12-27
  recorded_at: '2026-12-27T05:33:38.000Z'
semantic_inventory:
  - claim_key: CLAIM-68ADF2B7AE95E953
    claim_text: The simulated broker must go by the clock of a past that is played when the trading is made with one, and by the database's otherwise
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 133
    subjects:
      - core.demo_replay_clock
  - claim_key: CLAIM-E0D57854C519B04A
    claim_text: serve must never make it with one
    role: normative
    status: ontology_gap
    span:
      start: 135
      end: 168
    subjects:
      - core.demo_replay_clock
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6761e9386b0317848bf501d6aa2986f6ce84a21ac89144457b70aa7fe1746fb2
logic_claims:
  - CLAIM-68ADF2B7AE95E953
  - CLAIM-E0D57854C519B04A
id: REQ-core-demo-past-clock
type: req
---
The simulated broker must go by the clock of a past that is played when the trading is made with one, and by the database's otherwise; serve must never make it with one.

## Context

Orders of a past have to fill on its days, and a clock of the process' own would let replicas disagree (D-300). This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-68 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's request for the demo's seed run, 2026-12-27.