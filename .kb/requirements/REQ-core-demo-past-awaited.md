---
title: A demo's trading waits until its past is complete
status: open
firmness: exploratory
tags:
  - core
  - decision:D-68
  - decision:D-300
semantic_text: In a demo the core must run the trading's loops, look at a fief or a wake, wake an agent, forget old wakes, end expired approvals and run the Inbox's checks only while the demo marker is there and doesn't say that its past is incomplete, must go on with all of it once the past is complete, and any other core must not wait.
rationale: 'The seed run plays a year through the same gateway and the same database (D-300). To a serving core''s clock each wake and each approval of that year is overdue, so it would end them while they are played. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-68 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the end-to-end trial in which a serving core ended the wakes of the played history, 2026-12-31
  recorded_at: '2026-12-31T15:25:19.000Z'
semantic_inventory:
  - claim_key: CLAIM-97F8795C2C79556B
    claim_text: In a demo the core must run the trading's loops, look at a fief or a wake, wake an agent, forget old wakes, end expired approvals and run the Inbox's checks only while the demo marker is there and doesn't say that its past is incomplete, must go on with all of it once the past is complete, and any other core must not wait
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 323
    subjects:
      - core.demo_replay_gate
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f1ba6ee8e975039489b9684565a0dce22591f1701e7c68826842603a8a1bd54b
logic_claims:
  - CLAIM-97F8795C2C79556B
id: REQ-core-demo-past-awaited
type: req
---
In a demo the core must run the trading's loops, look at a fief or a wake, wake an agent, forget old wakes, end expired approvals and run the Inbox's checks only while the demo marker is there and doesn't say that its past is incomplete, must go on with all of it once the past is complete, and any other core must not wait.

## Context

The seed run plays a year through the same gateway and the same database (D-300). To a serving core's clock each wake and each approval of that year is overdue, so it would end them while they are played. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-68 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the end-to-end trial in which a serving core ended the wakes of the played history, 2026-12-31.