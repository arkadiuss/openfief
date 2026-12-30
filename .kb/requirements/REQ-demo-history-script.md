---
title: The demo's history has each part D-300 names, whatever day the demo is loaded
status: open
firmness: exploratory
tags:
  - demo
  - decision:D-300
  - decision:D-305
semantic_text: The script of the demo's agent history must have, on any day the demo is loaded, orders the owner approves, intents the rules deny, a suspension at the drawdown limit, a kill and its clearing, a direct trade and a fief that ends in autotrade. It must say what the owner and the agent do and never what is filled, denied or suspended. A history that lacks a part must not count as done.
rationale: 'The dataset''s prices depend on the day the demo is loaded, so a script with fixed days alone could miss the drawdown limit. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-300 and D-305 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T11:38:34.000Z'
semantic_inventory:
  - claim_key: CLAIM-435BB5F57E5EDBD4
    claim_text: The script of the demo's agent history must have, on any day the demo is loaded, orders the owner approves, intents the rules deny, a suspension at the drawdown limit, a kill and its clearing, a direct trade and a fief that ends in autotrade
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 241
    subjects:
      - demo.history_script
  - claim_key: CLAIM-42142AC0C107FEC3
    claim_text: It must say what the owner and the agent do and never what is filled, denied or suspended
    role: normative
    status: ontology_gap
    span:
      start: 243
      end: 332
    subjects:
      - demo.history_script
  - claim_key: CLAIM-FC8A60A188206EDB
    claim_text: A history that lacks a part must not count as done
    role: normative
    status: missing
    span:
      start: 334
      end: 384
    subjects:
      - demo.history_script
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a9fc619ee93c10c7f93f45f2fbe1d1a8a9cbf389a8de82d215a0130e4a0c442c
logic_claims:
  - CLAIM-435BB5F57E5EDBD4
  - CLAIM-42142AC0C107FEC3
  - CLAIM-FC8A60A188206EDB
id: REQ-demo-history-script
type: req
---
The script of the demo's agent history must have, on any day the demo is loaded, orders the owner approves, intents the rules deny, a suspension at the drawdown limit, a kill and its clearing, a direct trade and a fief that ends in autotrade. It must say what the owner and the agent do and never what is filled, denied or suspended. A history that lacks a part must not count as done.

## Context

The dataset's prices depend on the day the demo is loaded, so a script with fixed days alone could miss the drawdown limit. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-300 and D-305 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30.