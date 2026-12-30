---
title: The page of an active fief past its lease says that fees did it and that it can't buy
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-236
origin:
  kind: agent
  ref: Author decisions D-229, D-236 and D-307 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27
  recorded_at: '2026-12-30T15:01:44.998Z'
semantic_text: The page of an active fief whose usage is past its lease says that fees took it there, that nothing is available for a buy and that it can still sell what it holds.
rationale: Only fees can take an active fief past its lease, and without the words an agent that stopped buying would look broken.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: fa4d99bb516a77f37d12a40c2c1b9d5b1cc9f7b2c6712e23ab866c3e6606e810
semantic_inventory:
  - claim_key: CLAIM-EE26F7FA6BA10D3B
    claim_text: The page of an active fief whose usage is past its lease says that fees took it there, that nothing is available for a buy and that it can still sell what it holds
    role: descriptive
    status: missing
    span:
      start: 0
      end: 163
    subjects:
      - ui.fief_fees_past_lease
logic_claims:
  - CLAIM-EE26F7FA6BA10D3B
id: REQ-ui-fief-fees-past-lease
type: req
---
The page of an active fief whose usage is past its lease says that fees took it there, that nothing is available for a buy and that it can still sell what it holds.

## Context

Only fees can take an active fief past its lease, and without the words an agent that stopped buying would look broken. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-229, D-236 and D-307 in section 4 of docs/DESIGN.md with the coordinator session's brief on what the owner changes of a fief, 2026-12-27.