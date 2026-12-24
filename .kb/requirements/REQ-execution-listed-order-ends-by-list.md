---
title: An order the broker lists as done ends by the list when settled
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-292
semantic_text: An order that the owner settles and that the broker's list shows done ends by what the list says, in the same step as the other orders they settle with it.
rationale: What the broker says isn't the owner's word, so no approval has to name it. Ending it before the others were checked would leave a settling half done that was refused.
origin:
  kind: agent
  ref: Coordinator session's brief to fix four findings of a review of the order gateway on accounts kept for agents (F1 to F4), under decisions D-279, D-281 and D-292, docs/DESIGN.md at f398d0ac, 2026-12-24
  recorded_at: '2026-12-24T17:07:45.614Z'
semantic_inventory:
  - claim_key: CLAIM-AB6E9A78E749C9DB
    claim_text: An order that the owner settles and that the broker's list shows done ends by what the list says, in the same step as the other orders they settle with it
    role: descriptive
    status: missing
    span:
      start: 0
      end: 154
    subjects:
      - execution.listed-order-end
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 03ec8bceb295b57ce097dfd724e01303f858fbce0a308be1131df15f919a6d83
logic_claims:
  - CLAIM-AB6E9A78E749C9DB
id: REQ-execution-listed-order-ends-by-list
type: req
---
An order that the owner settles and that the broker's list shows done ends by what the list says, in the same step as the other orders they settle with it.

## Context

What the broker says isn't the owner's word, so no approval has to name it. Ending it before the others were checked would leave a settling half done that was refused.

## Source

> **[D-292]** Unaccounted orders for the same instrument on one account are settled together in one step, since a buy and a sale could each hide the other's fill.

Author decision D-292 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the review's findings, 2026-12-24.