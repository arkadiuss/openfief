---
title: The trading core runs the agents' wakes
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-260
  - decision:D-211
semantic_text: A core that trades must look for agents to wake, enter each state of a wake in the audit log in the transaction that stores it, hold one database connection at most for each step of a wake, and end a running wake once it begins to stop.
rationale: 'A step that waited for a second connection while it held one would stop every other user of the pool. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-211 and D-260 in section 4 of docs/DESIGN.md, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26
  recorded_at: '2026-12-26T19:28:30.000Z'
semantic_inventory:
  - claim_key: CLAIM-72C3228576408068
    claim_text: A core that trades must look for agents to wake, enter each state of a wake in the audit log in the transaction that stores it, hold one database connection at most for each step of a wake, and end a running wake once it begins to stop
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 235
    subjects:
      - core.alarm_clock
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a9332b2d663d2f8d80d52542c5505e1d369111048c826d1bbab021ee129538cd
logic_claims:
  - CLAIM-72C3228576408068
id: REQ-core-wakes-served
type: req
---
A core that trades must look for agents to wake, enter each state of a wake in the audit log in the transaction that stores it, hold one database connection at most for each step of a wake, and end a running wake once it begins to stop.

## Context

A step that waited for a second connection while it held one would stop every other user of the pool. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-211 and D-260 in section 4 of docs/DESIGN.md, with the coordinator session's plan for the first milestone of agent trading, 2026-12-26.