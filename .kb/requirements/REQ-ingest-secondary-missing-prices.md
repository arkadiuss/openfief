---
title: Missing prices say when nothing the owner holds is missing
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: The ingest context must mark, in the sync request to a market-data connector, the instruments that only a fief may trade, and must keep how many of a reason's missing prices are secondary; an instance's status must give the most of a reason's missing prices that weren't secondary in a sync of the 24 hours, and say that the reason is about secondary ones only while that is none; a count that is missing or wrong must count as no secondary ones.
origin:
  kind: agent
  ref: Coordinator session's review of the missing-prices items, 2026-12-25
  recorded_at: '2026-12-25T17:15:36.921Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 29c80b93b02ea2a5df2572dcdfd657b50990c7ec4e0c107453caff90ff9c17b1
semantic_inventory:
  - claim_key: CLAIM-4DCDC7E95F4D5F31
    claim_text: The ingest context must mark, in the sync request to a market-data connector, the instruments that only a fief may trade, and must keep how many of a reason's missing prices are secondary
    role: normative
    status: missing
    span:
      start: 0
      end: 187
    subjects:
      - ingest.missing_prices
  - claim_key: CLAIM-AB929D07FAD6AA2B
    claim_text: an instance's status must give the most of a reason's missing prices that weren't secondary in a sync of the 24 hours, and say that the reason is about secondary ones only while that is none
    role: normative
    status: missing
    span:
      start: 189
      end: 379
    subjects:
      - ingest.missing_prices
  - claim_key: CLAIM-1FE643B599866BA7
    claim_text: a count that is missing or wrong must count as no secondary ones
    role: normative
    status: missing
    span:
      start: 381
      end: 445
    subjects:
      - ingest.missing_prices
logic_claims:
  - CLAIM-4DCDC7E95F4D5F31
  - CLAIM-AB929D07FAD6AA2B
  - CLAIM-1FE643B599866BA7
id: REQ-ingest-secondary-missing-prices
type: req
pair_reviews:
  - with: REQ-ingest-missing-prices
    verdict: no_conflict
    separated_by: how many of a reason's missing prices are secondary, which this requirement adds, against how many are missing and why, which it leaves as it is
    claims:
      - claim_key: CLAIM-4DCDC7E95F4D5F31
      - claim_key: CLAIM-AB929D07FAD6AA2B
      - claim_key: CLAIM-1FE643B599866BA7
    origin:
      kind: agent
      ref: Coordinator session's review of the fiefs' prices, findings P-3 to P-6, 2026-12-25
---
The ingest context must mark, in the sync request to a market-data connector, the instruments that only a fief may trade, and must keep how many of a reason's missing prices are secondary; an instance's status must give the most of a reason's missing prices that weren't secondary in a sync of the 24 hours, and say that the reason is about secondary ones only while that is none; a count that is missing or wrong must count as no secondary ones.

## Context

Fiefs' and watched instruments come last on a small plan and may never get a price, which must neither alarm the owner nor hide a holding without one. A connector that doesn't know the fields is read as before. This requirement is exploratory, for the author to confirm or change.

## Source

Coordinator session's review of the missing-prices items, 2026-12-25