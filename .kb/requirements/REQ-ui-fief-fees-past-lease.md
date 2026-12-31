---
title: The page of an active fief past its lease says so and that it can't buy
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-236
origin:
  kind: agent
  ref: Author decisions D-229, D-236 and D-307 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-30T17:25:28.311Z'
semantic_text: The page of an active fief whose usage is past its lease says that it uses more than its lease and that nothing is available for a buy, and unless it is in draft-only that it can still sell what it holds.
rationale: Fees take an active fief past its lease, or a fill at a worse price before it was approved again, and without the words an agent that stopped buying would look broken.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: b721735dee2b54eff3c4b02e435be7ec198b2070fd3641c109b8303c669bc310
semantic_inventory:
  - claim_key: CLAIM-18CA93C1A2BF358D
    claim_text: The page of an active fief whose usage is past its lease says that it uses more than its lease and that nothing is available for a buy, and unless it is in draft-only that it can still sell what it holds
    role: exception
    status: ontology_gap
    span:
      start: 0
      end: 203
    subjects:
      - ui.fief_fees_past_lease
logic_claims:
  - CLAIM-18CA93C1A2BF358D
id: REQ-ui-fief-fees-past-lease
type: req
---
The page of an active fief whose usage is past its lease says that it uses more than its lease and that nothing is available for a buy, and unless it is in draft-only that it can still sell what it holds.

## Context

Fees take an active fief past its lease, or a fill at a worse price before it was approved again, and without the words an agent that stopped buying would look broken. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-229, D-236 and D-307 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27.