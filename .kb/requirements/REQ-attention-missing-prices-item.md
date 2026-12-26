---
title: A market-data connector's missing prices raise one item per reason
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: The attention sweep must raise one item of kind prices-missing per connector instance and reason of its missing prices, in the core's own words with how many instruments and indices are missing and naming none; an acknowledged item must open again only when more are missing than when it was acknowledged, or more of those the owner holds or targets; the item must clear once a day of syncs passed without the reason.
origin:
  kind: agent
  ref: Coordinator session's approved plan for missing prices, 2026-12-25
  recorded_at: '2026-12-25T06:06:49.539Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a9f59f84276892fc5e81af0182250c7e14a1999a21c3fffd0dc906dc41ffe169
semantic_inventory:
  - claim_key: CLAIM-BF1295172C99D4E9
    claim_text: The attention sweep must raise one item of kind prices-missing per connector instance and reason of its missing prices, in the core's own words with how many instruments and indices are missing and naming none
    role: normative
    status: missing
    span:
      start: 0
      end: 209
    subjects:
      - attention.prices_missing_item
  - claim_key: CLAIM-28681F0C4E7DDD98
    claim_text: an acknowledged item must open again only when more are missing than when it was acknowledged, or more of those the owner holds or targets
    role: normative
    status: missing
    span:
      start: 211
      end: 349
    subjects:
      - attention.prices_missing_item
  - claim_key: CLAIM-93EA25C8A7C49A18
    claim_text: the item must clear once a day of syncs passed without the reason
    role: normative
    status: missing
    span:
      start: 351
      end: 416
    subjects:
      - attention.prices_missing_item
logic_claims:
  - CLAIM-BF1295172C99D4E9
  - CLAIM-28681F0C4E7DDD98
  - CLAIM-93EA25C8A7C49A18
id: REQ-attention-missing-prices-item
type: req
pair_reviews:
  - with: REQ-attention-secondary-missing-prices
    verdict: no_conflict
    separated_by: when an item about a reason is raised, opened again and cleared, which this requirement fixes, against which subject an item about secondary prices alone has
    claims:
      - claim_key: CLAIM-BF1295172C99D4E9
      - claim_key: CLAIM-28681F0C4E7DDD98
      - claim_key: CLAIM-93EA25C8A7C49A18
    origin:
      kind: agent
      ref: Coordinator session's review of the fiefs' prices, findings P-3 to P-6, 2026-12-25
---
The attention sweep must raise one item of kind prices-missing per connector instance and reason of its missing prices, in the core's own words with how many instruments and indices are missing and naming none; an acknowledged item must open again only when more are missing than when it was acknowledged, or more of those the owner holds or targets; the item must clear once a day of syncs passed without the reason.

## Context

A used-up quota made one item per sync, six a day, each saying only that a row was left out. Refines REQ-core-attention-item-store and REQ-attention-reconcile. This requirement is exploratory: it records how the implementation reads D-130 and D-196, for the author to confirm or change.

## Source

Coordinator session's approved plan for missing prices, 2026-12-25