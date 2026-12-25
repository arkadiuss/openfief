---
title: When EODHD refuses further requests, the eodhd plugin delivers what it fetched and starts the next sync with the rest
status: open
firmness: exploratory
tags:
  - plugins
  - decision:D-51
semantic_text: When EODHD refuses further requests of a sync with 402 or 429, the eodhd plugin asks for nothing more in that sync; the plugin delivers what it fetched before the refusal with its marks and one ingest problem that names the reason and counts the instruments and indices without a new price; a refused instrument or index keeps its mark and comes first in the next sync in the order of the refusals; a refusal of a sync's first request fails the sync with an error that names the reason.
rationale: A sync that failed as a whole threw away what it had fetched and used the quota up again each day, so nothing was ever stored.
origin:
  kind: agent
  ref: Coordinator session's brief on EODHD's used-up quota, 2026-12-25
  recorded_at: '2026-12-25T04:25:59.787Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5820d2a99b4a23079a65bf15218d3e76b87088229360327c2a548748319076b3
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
  - claim_key: CLAIM-33B971BC07F3FAD6
    claim_text: the plugin delivers what it fetched before the refusal with its marks and one ingest problem that names the reason and counts the instruments and indices without a new price
    role: normative
    status: missing
    span:
      start: 116
      end: 289
    subjects:
      - plugins.eodhd_quota
  - claim_key: CLAIM-F7F194D2DDC9317B
    claim_text: a refused instrument or index keeps its mark and comes first in the next sync in the order of the refusals
    role: descriptive
    status: missing
    span:
      start: 291
      end: 397
    subjects:
      - plugins.eodhd_quota
  - claim_key: CLAIM-2CE33F55C1A9840A
    claim_text: a refusal of a sync's first request fails the sync with an error that names the reason
    role: descriptive
    status: missing
    span:
      start: 399
      end: 485
    subjects:
      - plugins.eodhd_quota
logic_claims:
  - CLAIM-C905729B0D62AC9E
  - CLAIM-33B971BC07F3FAD6
  - CLAIM-F7F194D2DDC9317B
  - CLAIM-2CE33F55C1A9840A
id: REQ-plugins-eodhd-quota
type: req
---
When EODHD refuses further requests of a sync with 402 or 429, the eodhd plugin asks for nothing more in that sync; the plugin delivers what it fetched before the refusal with its marks and one ingest problem that names the reason and counts the instruments and indices without a new price; a refused instrument or index keeps its mark and comes first in the next sync in the order of the refusals; a refusal of a sync's first request fails the sync with an error that names the reason.

## Context

A sync that failed as a whole threw away what it had fetched and used the quota up again each day, so nothing was ever stored. This requirement is exploratory: it records how the implementation reads D-51, for the author to confirm or change.

## Source

Coordinator session's brief on EODHD's used-up quota, 2026-12-25