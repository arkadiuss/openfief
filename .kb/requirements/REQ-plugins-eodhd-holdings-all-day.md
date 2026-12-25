---
title: eodhd keeps back the quota that the day's further syncs need for the holdings
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: The eodhd plugin must keep back from the instruments and indices the owner neither holds nor targets as many of the day's requests as the holdings and targets need in the syncs the quota day still has and in one more; when EODHD's usage can't be read it must ask for the others only in a sync after which it expects none that day.
origin:
  kind: agent
  ref: Coordinator session's review of the fiefs' prices, findings P-1, P-2 and P-7, 2026-12-25
  recorded_at: '2026-12-25T21:10:24.520Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8a58b30d24daa6fc2e1f684a4dbb2f0974b3629729260a391d355335e36e3fd8
semantic_inventory:
  - claim_key: CLAIM-3D0A642DE6594A6D
    claim_text: The eodhd plugin must keep back from the instruments and indices the owner neither holds nor targets as many of the day's requests as the holdings and targets need in the syncs the quota day still has and in one more
    role: normative
    status: missing
    span:
      start: 0
      end: 216
    subjects:
      - plugins.eodhd_quota_day
  - claim_key: CLAIM-17A63BD8CFC00876
    claim_text: when EODHD's usage can't be read it must ask for the others only in a sync after which it expects none that day
    role: condition
    status: missing
    span:
      start: 218
      end: 329
    subjects:
      - plugins.eodhd_quota_day
logic_claims:
  - CLAIM-3D0A642DE6594A6D
  - CLAIM-17A63BD8CFC00876
id: REQ-plugins-eodhd-holdings-all-day
type: req
---
The eodhd plugin must keep back from the instruments and indices the owner neither holds nor targets as many of the day's requests as the holdings and targets need in the syncs the quota day still has and in one more; when EODHD's usage can't be read it must ask for the others only in a sync after which it expects none that day.

## Context

D-93 puts holdings and model targets first where the quota runs short, and a quota is a day's, not a sync's. The core doesn't tell its interval, so the plugin counts it from its watermark. This requirement is exploratory, for the author to confirm or change.

## Source

Coordinator session's review of the fiefs' prices, findings P-1, P-2 and P-7, 2026-12-25