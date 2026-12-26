---
title: The read API gives a price's volume
status: open
firmness: exploratory
tags:
  - views
semantic_text: The read API must give each stored price of an instrument with the units traded that day as a decimal string, and an empty one when its source gave no volume.
rationale: The approval's page needs to know whether a volume exists. No volume isn't a volume of zero (D-273).
origin:
  kind: agent
  ref: Coordinator session's brief to show whether an approval's instruments have prices, 2026-12-25
  recorded_at: '2026-12-25T09:04:55.844Z'
semantic_inventory:
  - claim_key: CLAIM-3F240CC0E92BEC3C
    claim_text: The read API must give each stored price of an instrument with the units traded that day as a decimal string, and an empty one when its source gave no volume
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 157
    subjects:
      - views.price_volume
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6eee47a3775a67e1ae5f0da1add41256ff92f22d9c50965f40b13d7b586b627d
logic_claims:
  - CLAIM-3F240CC0E92BEC3C
id: REQ-views-price-volume
type: req
---
The read API must give each stored price of an instrument with the units traded that day as a decimal string, and an empty one when its source gave no volume.

## Context

The approval's page needs to know whether a volume exists. No volume isn't a volume of zero (D-273).

## Source

> a decimal in the API's own form (never a float), empty when the source gave none, the same access as the close

Coordinator session's brief to show whether an approval's instruments have prices, 2026-12-25; D-273.