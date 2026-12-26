---
title: Missing prices of nothing the owner holds are an item of their own
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: The attention sweep must raise a reason for missing prices that is only about instruments and indices the owner neither holds nor targets as an item of its own, whose words say so.
origin:
  kind: agent
  ref: Coordinator session's review of the missing-prices items, 2026-12-25
  recorded_at: '2026-12-25T17:16:29.556Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6492c13112d6c16dd4013a30c6bc1acbc422a35b8106137f307e37953067f205
semantic_inventory:
  - claim_key: CLAIM-FD9968A71B2432D0
    claim_text: The attention sweep must raise a reason for missing prices that is only about instruments and indices the owner neither holds nor targets as an item of its own, whose words say so
    role: normative
    status: missing
    span:
      start: 0
      end: 179
    subjects:
      - attention.prices_missing_item
logic_claims:
  - CLAIM-FD9968A71B2432D0
id: REQ-attention-secondary-missing-prices
type: req
pair_reviews:
  - with: REQ-attention-missing-prices-item
    verdict: no_conflict
    separated_by: which subject an item about secondary prices alone has, which this requirement fixes, against when an item about a reason is raised and cleared
    claims:
      - claim_key: CLAIM-FD9968A71B2432D0
    origin:
      kind: agent
      ref: Coordinator session's review of the missing-prices items, 2026-12-25
---
The attention sweep must raise a reason for missing prices that is only about instruments and indices the owner neither holds nor targets as an item of its own, whose words say so.

## Context

Refines REQ-attention-missing-prices-item: with one item per reason, an acknowledged one about watched instruments would hide a holding without a price. This requirement is exploratory, for the author to confirm or change.

## Source

Coordinator session's review of the missing-prices items, 2026-12-25