---
title: eodhd keeps the listing it found for an instrument
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: The eodhd plugin must keep the listing it found for an instrument in its watermark and ask EODHD for the listing again only when it was found more than thirty days ago, when it was found more than seven days ago and has brought no new close for as long, when the config names another exchange, or when EODHD doesn't know its ticker.
origin:
  kind: agent
  ref: Coordinator session's review of the missing-prices items, 2026-12-25
  recorded_at: '2026-12-25T17:09:57.307Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d613686731b58a3e193f77af83b4f7408f3bd2be6cbd2672e3340b424956dcdf
semantic_inventory:
  - claim_key: CLAIM-B746C602A08932B0
    claim_text: The eodhd plugin must keep the listing it found for an instrument in its watermark and ask EODHD for the listing again only when it was found more than thirty days ago, when it was found more than seven days ago and has brought no new close for as long, when the config names another exchange, or when EODHD doesn't know its ticker
    role: normative
    status: missing
    span:
      start: 0
      end: 331
    subjects:
      - plugins.eodhd_listing
logic_claims:
  - CLAIM-B746C602A08932B0
id: REQ-plugins-eodhd-kept-listing
type: req
---
The eodhd plugin must keep the listing it found for an instrument in its watermark and ask EODHD for the listing again only when it was found more than thirty days ago, when it was found more than seven days ago and has brought no new close for as long, when the config names another exchange, or when EODHD doesn't know its ticker.

## Context

Each instrument cost two requests a sync, one of them for a listing that rarely changes, and EODHD's small plan has 20 a day. Thirty days bound how long a changed listing currency goes unseen. This requirement is exploratory, for the author to confirm or change.

## Source

Coordinator session's review of the missing-prices items, 2026-12-25