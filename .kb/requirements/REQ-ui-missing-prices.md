---
title: The plugins page and the Ask box say why a connector's prices are missing
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: The built-in UI must say on the plugins page and in the Ask box's answer about a connector's syncs why its prices were missing in the last day; it must say when its latest sync brought no prices and when the last one that did ended, and never call such a sync working; it must name a larger plan with the provider only for a used-up request limit.
origin:
  kind: agent
  ref: Coordinator session's approved plan for missing prices, 2026-12-25
  recorded_at: '2026-12-25T06:06:59.182Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: efa42123cd357107e947861377b85f490ac91ab4c6cb631512da3a5931471283
semantic_inventory:
  - claim_key: CLAIM-D264A8F5E546535B
    claim_text: The built-in UI must say on the plugins page and in the Ask box's answer about a connector's syncs why its prices were missing in the last day
    role: normative
    status: missing
    span:
      start: 0
      end: 142
    subjects:
      - ui.missing_prices_note
  - claim_key: CLAIM-69E2FFDA20B42539
    claim_text: it must say when its latest sync brought no prices and when the last one that did ended, and never call such a sync working
    role: normative
    status: missing
    span:
      start: 144
      end: 267
    subjects:
      - ui.missing_prices_note
  - claim_key: CLAIM-66079836CCD6B027
    claim_text: it must name a larger plan with the provider only for a used-up request limit
    role: normative
    status: missing
    span:
      start: 269
      end: 346
    subjects:
      - ui.missing_prices_note
logic_claims:
  - CLAIM-D264A8F5E546535B
  - CLAIM-69E2FFDA20B42539
  - CLAIM-66079836CCD6B027
id: REQ-ui-missing-prices
type: req
---
The built-in UI must say on the plugins page and in the Ask box's answer about a connector's syncs why its prices were missing in the last day; it must say when its latest sync brought no prices and when the last one that did ended, and never call such a sync working; it must name a larger plan with the provider only for a used-up request limit.

## Context

The coordinator asked that a sync that delivered nothing isn't shown as if all were well, and that the advice stands where the owner looks for the connector. How often the core syncs is a setting of the installation, which the page can't change, so it isn't advised. This requirement is exploratory, for the author to confirm or change.

## Source

Coordinator session's approved plan for missing prices, 2026-12-25