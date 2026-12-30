---
title: A history is played on a fresh load alone
status: open
firmness: exploratory
tags:
  - demo
  - decision:D-300
semantic_text: A load that a history follows must say in the demo marker that the history isn't complete, and must empty and load again a demo whose history isn't complete. It must leave a demo with a complete history alone. A load that no history follows must say nothing of one.
rationale: 'A history that broke off can''t be continued, and the demo''s trading waits only for a history that is to come. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-161 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T14:36:18.000Z'
semantic_inventory:
  - claim_key: CLAIM-5B3B00EC719A78ED
    claim_text: A load that a history follows must say in the demo marker that the history isn't complete, and must empty and load again a demo whose history isn't complete
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 156
    subjects:
      - demo.history_load
  - claim_key: CLAIM-D7550D86D7AD5C98
    claim_text: It must leave a demo with a complete history alone
    role: normative
    status: ontology_gap
    span:
      start: 158
      end: 208
    subjects:
      - demo.history_load
  - claim_key: CLAIM-0DCBA053FC5F1CE4
    claim_text: A load that no history follows must say nothing of one
    role: normative
    status: ontology_gap
    span:
      start: 210
      end: 264
    subjects:
      - demo.history_load
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c87e79d30d1fefd01b7a9ac87830c12013f6a2e60fc249002cec718b954df736
logic_claims:
  - CLAIM-5B3B00EC719A78ED
  - CLAIM-D7550D86D7AD5C98
  - CLAIM-0DCBA053FC5F1CE4
id: REQ-demo-history-load
type: req
---
A load that a history follows must say in the demo marker that the history isn't complete, and must empty and load again a demo whose history isn't complete. It must leave a demo with a complete history alone. A load that no history follows must say nothing of one.

## Context

A history that broke off can't be continued, and the demo's trading waits only for a history that is to come. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-161 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30.