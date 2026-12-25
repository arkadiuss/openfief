---
title: The plugins page lists the plugins when the sync statuses can't be read
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: When the core can't say how the connectors' syncs stand, the plugins page must still list the installed plugins with their trust and status, and leave out what it says about their syncs.
origin:
  kind: agent
  ref: Coordinator session's review of the missing-prices items, 2026-12-25
  recorded_at: '2026-12-25T16:58:26.247Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d6a115d343214a5b7ef494b133328084dbf7f4245c3c9b4d0422bbd3b03f344a
semantic_inventory:
  - claim_key: CLAIM-1AE5E24EB216EAB2
    claim_text: When the core can't say how the connectors' syncs stand, the plugins page must still list the installed plugins with their trust and status, and leave out what it says about their syncs
    role: condition
    status: missing
    span:
      start: 0
      end: 185
    subjects:
      - ui.plugins_page_without_syncs
logic_claims:
  - CLAIM-1AE5E24EB216EAB2
id: REQ-ui-plugins-without-sync-statuses
type: req
---
When the core can't say how the connectors' syncs stand, the plugins page must still list the installed plugins with their trust and status, and leave out what it says about their syncs.

## Context

Who signed a plugin and what it may do matters without its syncs, so a failure of the one read doesn't hide the other. This requirement is exploratory, for the author to confirm or change.

## Source

Coordinator session's review of the missing-prices items, 2026-12-25