---
title: The plugins page lists the plugins when the sync statuses can't be read
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: When the core can't say how the connectors' syncs stand, the plugins page must still list the installed plugins with their trust and status, leave out what it says about their syncs and, with a market-data connector installed, say that it can't tell whether prices are missing.
origin:
  kind: agent
  ref: Coordinator session's review of the missing-prices items, 2026-12-25
  recorded_at: '2026-12-25T16:58:26.247Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6eda3c922a350aa14aab21c5aecbcfb291291f7ff7a2ff79764c5a571e713c06
semantic_inventory:
  - claim_key: CLAIM-3469539999AD0E1A
    claim_text: When the core can't say how the connectors' syncs stand, the plugins page must still list the installed plugins with their trust
    role: condition
    status: missing
    span:
      start: 0
      end: 128
    subjects:
      - ui.plugins_page_without_syncs
  - claim_key: CLAIM-5A1BB1A46748C23A
    claim_text: status, leave out what it says about their syncs and, with a market-data connector installed, say that it can't tell whether prices are missing
    role: normative
    status: missing
    span:
      start: 133
      end: 276
    subjects:
      - ui.plugins_page_without_syncs
logic_claims:
  - CLAIM-3469539999AD0E1A
  - CLAIM-5A1BB1A46748C23A
id: REQ-ui-plugins-without-sync-statuses
type: req
---
When the core can't say how the connectors' syncs stand, the plugins page must still list the installed plugins with their trust and status, leave out what it says about their syncs and, with a market-data connector installed, say that it can't tell whether prices are missing.

## Context

Who signed a plugin and what it may do matters without its syncs, so a failure of the one read doesn't hide the other. This requirement is exploratory, for the author to confirm or change.

## Source

Coordinator session's review of the missing-prices items, 2026-12-25