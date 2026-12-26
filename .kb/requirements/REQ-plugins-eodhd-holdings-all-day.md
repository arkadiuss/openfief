---
title: eodhd keeps back the quota that the day's further syncs need for the holdings
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: The eodhd plugin must keep back from the instruments and indices the owner neither holds nor targets as many of the day's requests as the holdings and targets need in the syncs the quota day may still have and in one more, or at most two in the day's last sync; it must ask for none of those others once midnight GMT has passed since the sync began; when EODHD's usage can't be read it must ask for the others only in a sync after which it expects none that day.
origin:
  kind: agent
  ref: Coordinator session's review of the fiefs' prices, findings P-1, P-2 and P-7, 2026-12-25
  recorded_at: '2026-12-25T21:10:24.520Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 9a7d51ba85e729784d8099921d98f9bc88677932685faf854b299b8346cfafeb
semantic_inventory:
  - claim_key: CLAIM-855F1D29BF194968
    claim_text: The eodhd plugin must keep back from the instruments and indices the owner neither holds nor targets as many of the day's requests as the holdings and targets need in the syncs the quota day may still have and in one more, or at most two in the day's last sync
    role: normative
    status: missing
    span:
      start: 0
      end: 260
    subjects:
      - plugins.eodhd_quota_day
  - claim_key: CLAIM-0C2428D615F1F25F
    claim_text: it must ask for none of those others once midnight GMT has passed since the sync began
    role: normative
    status: missing
    span:
      start: 262
      end: 348
    subjects:
      - plugins.eodhd_quota_day
  - claim_key: CLAIM-17A63BD8CFC00876
    claim_text: when EODHD's usage can't be read it must ask for the others only in a sync after which it expects none that day
    role: condition
    status: missing
    span:
      start: 350
      end: 461
    subjects:
      - plugins.eodhd_quota_day
logic_claims:
  - CLAIM-855F1D29BF194968
  - CLAIM-0C2428D615F1F25F
  - CLAIM-17A63BD8CFC00876
id: REQ-plugins-eodhd-holdings-all-day
type: req
---
The eodhd plugin must keep back from the instruments and indices the owner neither holds nor targets as many of the day's requests as the holdings and targets need in the syncs the quota day may still have and in one more, or at most two in the day's last sync; it must ask for none of those others once midnight GMT has passed since the sync began; when EODHD's usage can't be read it must ask for the others only in a sync after which it expects none that day.

## Context

D-93 puts holdings and model targets first where the quota runs short, and a quota is a day's, not a sync's. The core doesn't tell its interval, so the plugin counts it from its watermark. This requirement is exploratory, for the author to confirm or change.

## Source

Coordinator session's review of the fiefs' prices, findings P-1, P-2 and P-7, 2026-12-25