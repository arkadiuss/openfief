---
title: The owner reads why a fief's instrument has no price
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: A fief's page must list the instruments the fief may trade, mark each that has no close of the last 30 days, and say why it has none and what the owner can do; the page of an open request to approve a new fief must say so when no installed connector is told what fiefs may trade.
origin:
  kind: agent
  ref: D-93 and D-123 in the longer texts that the coordinator session reports as approved, 2026-12-25
  recorded_at: '2026-12-25T19:34:21.417Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 444e3c9533dedac5a7b5dc7494d34bead9a484e3d9d811eabb20d5f4e660ea66
semantic_inventory:
  - claim_key: CLAIM-338EDBF917E26871
    claim_text: A fief's page must list the instruments the fief may trade, mark each that has no close of the last 30 days, and say why it has none and what the owner can do
    role: normative
    status: missing
    span:
      start: 0
      end: 158
    subjects:
      - ui.fief_without_price
  - claim_key: CLAIM-0CBD5EF9D9E45F73
    claim_text: the page of an open request to approve a new fief must say so when no installed connector is told what fiefs may trade
    role: normative
    status: missing
    span:
      start: 160
      end: 278
    subjects:
      - ui.fief_without_price
logic_claims:
  - CLAIM-338EDBF917E26871
  - CLAIM-0CBD5EF9D9E45F73
id: REQ-ui-fief-without-price
type: req
---
A fief's page must list the instruments the fief may trade, mark each that has no close of the last 30 days, and say why it has none and what the owner can do; the page of an open request to approve a new fief must say so when no installed connector is told what fiefs may trade.

## Context

D-123 asks for it on both pages, since the rules let no order through without a price. A request to approve a fief doesn't carry its instruments yet, so its page can't name them. The 30 days are ours. This requirement is exploratory, for the author to confirm or change.

## Source

D-93 and D-123 in the longer texts that the coordinator session reports as approved, 2026-12-25