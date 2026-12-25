---
title: When EODHD refuses further requests, the eodhd plugin delivers what it fetched and starts the next sync with the rest
status: open
firmness: exploratory
tags:
  - plugins
  - decision:D-51
semantic_text: When EODHD refuses further requests of a sync with 402 or 429, the eodhd plugin asks for nothing more in that sync; the plugin delivers what it fetched before the refusal with its marks and counts the instruments and indices without a new price among the delivery's missing prices, by the reason; a refused instrument or index keeps its mark and comes first in the next sync in the order of the refusals; a sync whose first request finds the quota used up still completes; a 429 at a sync's first request fails the sync with an error that names the reason.
rationale: A sync that failed as a whole threw away what it had fetched and used the quota up again each day, so nothing was ever stored.
origin:
  kind: agent
  ref: Coordinator session's brief on EODHD's used-up quota, 2026-12-25
  recorded_at: '2026-12-25T04:25:59.787Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7db60a4ca4bd5e1f59bf04887e98517015abeaf4b2d9b04dff70c0bb6adc4590
semantic_inventory:
  - claim_key: CLAIM-C905729B0D62AC9E
    claim_text: When EODHD refuses further requests of a sync with 402 or 429, the eodhd plugin asks for nothing more in that sync
    role: condition
    status: missing
    span:
      start: 0
      end: 114
    subjects:
      - plugins.eodhd_quota
  - claim_key: CLAIM-76C87ABF6A38A6D7
    claim_text: the plugin delivers what it fetched before the refusal with its marks and counts the instruments and indices without a new price among the delivery's missing prices, by the reason
    role: normative
    status: missing
    span:
      start: 116
      end: 295
    subjects:
      - plugins.eodhd_quota
  - claim_key: CLAIM-F7F194D2DDC9317B
    claim_text: a refused instrument or index keeps its mark and comes first in the next sync in the order of the refusals
    role: descriptive
    status: missing
    span:
      start: 297
      end: 403
    subjects:
      - plugins.eodhd_quota
  - claim_key: CLAIM-1245E18EBEE790E7
    claim_text: a sync whose first request finds the quota used up still completes
    role: descriptive
    status: missing
    span:
      start: 405
      end: 471
    subjects:
      - plugins.eodhd_quota
  - claim_key: CLAIM-F7F422E09941DB0A
    claim_text: a 429 at a sync's first request fails the sync with an error that names the reason
    role: descriptive
    status: missing
    span:
      start: 473
      end: 555
    subjects:
      - plugins.eodhd_quota
logic_claims:
  - CLAIM-C905729B0D62AC9E
  - CLAIM-76C87ABF6A38A6D7
  - CLAIM-F7F194D2DDC9317B
  - CLAIM-1245E18EBEE790E7
  - CLAIM-F7F422E09941DB0A
id: REQ-plugins-eodhd-quota
type: req
---
When EODHD refuses further requests of a sync with 402 or 429, the eodhd plugin asks for nothing more in that sync; the plugin delivers what it fetched before the refusal with its marks and counts the instruments and indices without a new price among the delivery's missing prices, by the reason; a refused instrument or index keeps its mark and comes first in the next sync in the order of the refusals; a sync whose first request finds the quota used up still completes; a 429 at a sync's first request fails the sync with an error that names the reason.

## Context

A sync that failed as a whole threw away what it had fetched and used the quota up again each day, so nothing was ever stored. This requirement is exploratory: it records how the implementation reads D-51, for the author to confirm or change.

## Source

Coordinator session's brief on EODHD's used-up quota, 2026-12-25