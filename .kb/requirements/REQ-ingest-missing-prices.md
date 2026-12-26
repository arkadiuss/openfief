---
title: A sync's missing prices are kept by reason and count and stand in the instance's status for a day
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: The ingest context must keep, with each completed sync of a market-data connector, how many instruments and indices got no new prices for each reason of a fixed list; the entries of a delivery and each count must be capped and an unknown reason must count as another reason, without refusing the delivery; an instance's status must give each reason that a sync had in the 24 hours before the latest successful sync, with the highest count, and when the last sync that brought prices ended; a connector or a core that doesn't know the field must still sync.
origin:
  kind: agent
  ref: Coordinator session's approved plan for missing prices, 2026-12-25
  recorded_at: '2026-12-25T06:06:35.965Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6f5b663a7e3b22297c81c4a986b18fcc389d0b06d08a6eee72403433d19803b7
semantic_inventory:
  - claim_key: CLAIM-FCC606036F986AB4
    claim_text: The ingest context must keep, with each completed sync of a market-data connector, how many instruments and indices got no new prices for each reason of a fixed list
    role: normative
    status: missing
    span:
      start: 0
      end: 165
    subjects:
      - ingest.missing_prices
  - claim_key: CLAIM-5B24CC0805ABA379
    claim_text: the entries of a delivery and each count must be capped and an unknown reason must count as another reason, without refusing the delivery
    role: normative
    status: missing
    span:
      start: 167
      end: 304
    subjects:
      - ingest.missing_prices
  - claim_key: CLAIM-782F09E6441BF5C9
    claim_text: an instance's status must give each reason that a sync had in the 24 hours before the latest successful sync, with the highest count, and when the last sync that brought prices ended
    role: normative
    status: missing
    span:
      start: 306
      end: 488
    subjects:
      - ingest.missing_prices
  - claim_key: CLAIM-450194EC599E0DC1
    claim_text: a connector or a core that doesn't know the field must still sync
    role: normative
    status: missing
    span:
      start: 490
      end: 555
    subjects:
      - ingest.missing_prices
logic_claims:
  - CLAIM-FCC606036F986AB4
  - CLAIM-5B24CC0805ABA379
  - CLAIM-782F09E6441BF5C9
  - CLAIM-450194EC599E0DC1
id: REQ-ingest-missing-prices
type: req
pair_reviews:
  - with: REQ-ingest-secondary-missing-prices
    verdict: no_conflict
    separated_by: how many prices are missing, why and for how long the status says so, which this requirement fixes, against how many of those are secondary
    claims:
      - claim_key: CLAIM-FCC606036F986AB4
      - claim_key: CLAIM-5B24CC0805ABA379
      - claim_key: CLAIM-782F09E6441BF5C9
      - claim_key: CLAIM-450194EC599E0DC1
    origin:
      kind: agent
      ref: Coordinator session's review of the missing-prices items, 2026-12-25
---
The ingest context must keep, with each completed sync of a market-data connector, how many instruments and indices got no new prices for each reason of a fixed list; the entries of a delivery and each count must be capped and an unknown reason must count as another reason, without refusing the delivery; an instance's status must give each reason that a sync had in the 24 hours before the latest successful sync, with the highest count, and when the last sync that brought prices ended; a connector or a core that doesn't know the field must still sync.

## Context

The core kept only the number of a delivery's problems, so the owner never read why prices were missing, and each sync raised an item of its own. A fixed list keeps a plugin's text away from the owner (GR-12). This requirement is exploratory: it records how the implementation reads D-130 and D-196, for the author to confirm or change.

## Source

Coordinator session's approved plan for missing prices, 2026-12-25