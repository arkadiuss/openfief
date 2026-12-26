---
title: The operator leaves alone what it didn't make
status: open
firmness: exploratory
tags:
  - plugins
  - decision:D-27
semantic_text: The operator must never delete or take over a Deployment or ServiceAccount of a plugin's name that lacks its labels, and must run nothing of that plugin beside one.
rationale: 'An object somebody made by hand may hold a pull secret or run a workload. Beside a foreign ServiceAccount the plugin would have an identity the operator doesn''t control. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decisions D-27, D-59 and D-261 in section 4 of docs/DESIGN.md, with the review of the fix for a replaced plugin's token, relayed by the coordinator session, 2026-12-26
  recorded_at: '2026-12-26T17:15:34.000Z'
semantic_inventory:
  - claim_key: CLAIM-7D8EEF65896E9397
    claim_text: The operator must never delete or take over a Deployment or ServiceAccount of a plugin's name that lacks its labels, and must run nothing of that plugin beside one
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 163
    subjects:
      - operator.foreign_namesake
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 47e34c52d0639eeced391585a80e048ecf5de8fdfb2674038cdb10eae25b04ec
logic_claims:
  - CLAIM-7D8EEF65896E9397
id: REQ-operator-name-taken
type: req
---
The operator must never delete or take over a Deployment or ServiceAccount of a plugin's name that lacks its labels, and must run nothing of that plugin beside one.

## Context

An object somebody made by hand may hold a pull secret or run a workload. Beside a foreign ServiceAccount the plugin would have an identity the operator doesn't control. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-27, D-59 and D-261 in section 4 of docs/DESIGN.md, with the review of the fix for a replaced plugin's token, relayed by the coordinator session, 2026-12-26.