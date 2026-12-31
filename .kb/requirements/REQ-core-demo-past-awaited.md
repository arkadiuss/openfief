---
title: A demo's trading waits until its past is complete
status: open
firmness: exploratory
tags:
  - core
  - decision:D-68
  - decision:D-300
semantic_text: In a demo the core must run the trading's loops, look at a fief or a wake, wake an agent, forget old wakes, end expired approvals, close the fiefs whose approval lapsed and run the Inbox's checks only while the demo marker is there and doesn't say that its past is incomplete, must go on with all of it once the past is complete, and any other core must not wait.
rationale: 'The seed run plays a year through the same gateway and the same database (D-300). To a serving core''s clock each wake and each approval of that year is overdue, so it would end them while they are played. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-68, D-239 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the demo's awaited past, 2026-12-31
  recorded_at: '2026-12-31T19:03:26.000Z'
semantic_inventory:
  - claim_key: CLAIM-0CF1C3787B5DFE78
    claim_text: In a demo the core must run the trading's loops, look at a fief or a wake, wake an agent, forget old wakes, end expired approvals, close the fiefs whose approval lapsed and run the Inbox's checks only while the demo marker is there and doesn't say that its past is incomplete, must go on with all of it once the past is complete, and any other core must not wait
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 362
    subjects:
      - core.demo_replay_gate
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5fb66f5d5f104f7d08b7852a9b52ad58c4072077e5d77a6015258d18fbc75755
logic_claims:
  - CLAIM-0CF1C3787B5DFE78
id: REQ-core-demo-past-awaited
type: req
---
In a demo the core must run the trading's loops, look at a fief or a wake, wake an agent, forget old wakes, end expired approvals, close the fiefs whose approval lapsed and run the Inbox's checks only while the demo marker is there and doesn't say that its past is incomplete, must go on with all of it once the past is complete, and any other core must not wait.

## Context

The seed run plays a year through the same gateway and the same database (D-300). To a serving core's clock each wake and each approval of that year is overdue, so it would end them while they are played. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-68, D-239 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review of the demo's awaited past, 2026-12-31.