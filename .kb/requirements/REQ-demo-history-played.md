---
title: The demo's history is played through the real gateway, once and to its end
status: open
firmness: exploratory
tags:
  - demo
  - core
  - decision:D-300
  - decision:D-68
  - decision:D-183
semantic_text: The run that plays the demo's agent history must act the script out through the same trading that a serving core has, with approvals and a kill signed by a passkey of the run, only in a database with the demo marker, and only for the install of the scripted agent. It must play nothing that would be later than the real time at its start. It must note that the history is complete in the transaction that removes that passkey and ends its sessions, must do nothing once it is complete, and must refuse to go on from a run that broke off. When it stops, its message must name the day, the cause and what to do next.
rationale: 'D-300 has nothing written around the gateway, a passkey left behind would be a way in that nobody holds, and a core that serves the demo afterwards must not write earlier times behind the history. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-68, D-183 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30
  recorded_at: '2026-12-30T15:35:28.000Z'
semantic_inventory:
  - claim_key: CLAIM-3ACF5E38B321660D
    claim_text: The run that plays the demo's agent history must act the script out through the same trading that a serving core has, with approvals and a kill signed by a passkey of the run, only in a database with the demo marker, and only for the install of the scripted agent
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 263
    subjects:
      - demo.history_run
  - claim_key: CLAIM-53790D9EF2967129
    claim_text: It must play nothing that would be later than the real time at its start
    role: normative
    status: ontology_gap
    span:
      start: 265
      end: 337
    subjects:
      - demo.history_run
  - claim_key: CLAIM-969CBD9DBE22EA99
    claim_text: It must note that the history is complete in the transaction that removes that passkey
    role: normative
    status: ontology_gap
    span:
      start: 339
      end: 425
    subjects:
      - demo.history_run
  - claim_key: CLAIM-D69B08102A969F02
    claim_text: ends its sessions, must do nothing once it is complete, and must refuse to go on from a run that broke off
    role: normative
    status: ontology_gap
    span:
      start: 430
      end: 536
    subjects:
      - demo.history_run
  - claim_key: CLAIM-850F4D7DFFE8D2D6
    claim_text: When it stops, its message must name the day, the cause and what to do next
    role: condition
    status: missing
    span:
      start: 538
      end: 613
    subjects:
      - demo.history_run
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 1fe42f06e010092ea7e0ec2044be355c393e7e992706b5ed8b2adb663fe860f8
logic_claims:
  - CLAIM-3ACF5E38B321660D
  - CLAIM-53790D9EF2967129
  - CLAIM-969CBD9DBE22EA99
  - CLAIM-D69B08102A969F02
  - CLAIM-850F4D7DFFE8D2D6
id: REQ-demo-history-played
type: req
---
The run that plays the demo's agent history must act the script out through the same trading that a serving core has, with approvals and a kill signed by a passkey of the run, only in a database with the demo marker, and only for the install of the scripted agent. It must play nothing that would be later than the real time at its start. It must note that the history is complete in the transaction that removes that passkey and ends its sessions, must do nothing once it is complete, and must refuse to go on from a run that broke off. When it stops, its message must name the day, the cause and what to do next.

## Context

D-300 has nothing written around the gateway, a passkey left behind would be a way in that nobody holds, and a core that serves the demo afterwards must not write earlier times behind the history. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-68, D-183 and D-300 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the demo's history, 2026-12-30.