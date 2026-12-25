---
title: eodhd prices holdings and model targets before the rest
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: The eodhd plugin must ask EODHD first for the instruments and indices the owner holds or targets, then for the instruments the request marks as a fief's, then for those only its config lists, and must count the last two classes as secondary among the missing prices; it must take everything in a request without marks as held or a target.
origin:
  kind: agent
  ref: Coordinator session's review of the missing-prices items, 2026-12-25
  recorded_at: '2026-12-25T17:14:03.417Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 32f132a2b90d04da9329360bb746d9d63e628fa25bb0fedf6b6c702841b0f149
semantic_inventory:
  - claim_key: CLAIM-134B18D8C84212DF
    claim_text: The eodhd plugin must ask EODHD first for the instruments
    role: normative
    status: missing
    span:
      start: 0
      end: 57
    subjects:
      - plugins.eodhd_quota
  - claim_key: CLAIM-264DFDDC076D2710
    claim_text: indices the owner holds or targets, then for the instruments the request marks as a fief's, then for those only its config lists, and must count the last two classes as secondary among the missing prices
    role: normative
    status: missing
    span:
      start: 62
      end: 265
    subjects:
      - plugins.eodhd_quota
  - claim_key: CLAIM-26C067690ECC47F9
    claim_text: it must take everything in a request without marks as held or a target
    role: normative
    status: missing
    span:
      start: 267
      end: 337
    subjects:
      - plugins.eodhd_quota
logic_claims:
  - CLAIM-134B18D8C84212DF
  - CLAIM-264DFDDC076D2710
  - CLAIM-26C067690ECC47F9
id: REQ-plugins-eodhd-holdings-first
type: req
pair_reviews:
  - with: REQ-plugins-eodhd-quota
    verdict: no_conflict
    separated_by: the order of the classes of instruments, which this requirement fixes, against the order of the refusals within one class, which REQ-plugins-eodhd-quota fixes
    claims:
      - claim_key: CLAIM-134B18D8C84212DF
      - claim_key: CLAIM-264DFDDC076D2710
      - claim_key: CLAIM-26C067690ECC47F9
    origin:
      kind: agent
      ref: Coordinator session's review of the missing-prices items, 2026-12-25
---
The eodhd plugin must ask EODHD first for the instruments and indices the owner holds or targets, then for the instruments the request marks as a fief's, then for those only its config lists, and must count the last two classes as secondary among the missing prices; it must take everything in a request without marks as held or a target.

## Context

D-93 puts holdings and model targets first where the quota runs short. Within a class the order of REQ-plugins-eodhd-quota stays. This requirement is exploratory, for the author to confirm or change.

## Source

Coordinator session's review of the missing-prices items, 2026-12-25