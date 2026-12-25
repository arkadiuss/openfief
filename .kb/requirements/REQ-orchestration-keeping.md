---
title: An event is deleted once the last wake that took it ended 90 days ago, and a wake once it ended a year ago
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-260
semantic_text: An event is deleted once the last wake that took it ended 90 days ago, and a wake once it ended a year ago; both times are settings of the install, and a wake is kept at least as long as its events; an event that no wake has told the agent of, or that was set aside, isn't deleted.
rationale: The audit log keeps the states of each, so the rest needn't grow for ever, but nothing goes that somebody still has to see.
origin:
  kind: agent
  ref: Author decisions D-211, D-212 and D-260 in section 4 of docs/DESIGN.md, with the coordinator session's answers on how long events and wakes are kept, 2026-12-25
  recorded_at: '2026-12-25T01:10:49.901Z'
semantic_inventory:
  - claim_key: CLAIM-0660069745332202
    claim_text: An event is deleted once the last wake that took it ended 90 days ago, and a wake once it ended a year ago
    role: descriptive
    status: missing
    span:
      start: 0
      end: 106
    subjects:
      - orchestration.keeping
  - claim_key: CLAIM-EFDDB0D870754CC4
    claim_text: both times are settings of the install, and a wake is kept at least as long as its events
    role: descriptive
    status: missing
    span:
      start: 108
      end: 197
    subjects:
      - orchestration.keeping
  - claim_key: CLAIM-F88B28B2501B8AB1
    claim_text: an event that no wake has told the agent of, or that was set aside, isn't deleted
    role: descriptive
    status: missing
    span:
      start: 199
      end: 280
    subjects:
      - orchestration.keeping
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 874b49d7c6be3bd2a7456a35c18516a1a93a491a07a778ffa04a3e2d46e9effe
logic_claims:
  - CLAIM-0660069745332202
  - CLAIM-EFDDB0D870754CC4
  - CLAIM-F88B28B2501B8AB1
id: REQ-orchestration-keeping
type: req
---
An event is deleted once the last wake that took it ended 90 days ago, and a wake once it ended a year ago; both times are settings of the install, and a wake is kept at least as long as its events; an event that no wake has told the agent of, or that was set aside, isn't deleted.

## Context

The audit log keeps the states of each, so the rest needn't grow for ever, but nothing goes that somebody still has to see. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-211, D-212 and D-260 in section 4 of docs/DESIGN.md, with the coordinator session's answers on how long events and wakes are kept, 2026-12-25.