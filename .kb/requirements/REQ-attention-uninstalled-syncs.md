---
title: An uninstalled plugin's syncs need nothing from the owner
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: In a cluster, the attention checks of failing syncs and of missing prices must go only by the installed plugin instances, so that no item is raised for an uninstalled one and an open one clears; while the installed plugins aren't known, both checks must leave every item as it is.
origin:
  kind: agent
  ref: Coordinator session's review of the missing-prices items, 2026-12-25
  recorded_at: '2026-12-25T13:07:45.603Z'
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7df66fb6d3c39dfbe5864fc655946724b6da64c7947dfc496b7bc82792898f32
semantic_inventory:
  - claim_key: CLAIM-6E706DA184F19C10
    claim_text: In a cluster, the attention checks of failing syncs and of missing prices must go only by the installed plugin instances, so that no item is raised for an uninstalled one and an open one clears
    role: normative
    status: missing
    span:
      start: 0
      end: 193
    subjects:
      - attention.uninstalled_syncs
  - claim_key: CLAIM-345A675086F458FF
    claim_text: while the installed plugins aren't known, both checks must leave every item as it is
    role: normative
    status: missing
    span:
      start: 195
      end: 279
    subjects:
      - attention.uninstalled_syncs
logic_claims:
  - CLAIM-6E706DA184F19C10
  - CLAIM-345A675086F458FF
id: REQ-attention-uninstalled-syncs
type: req
---
In a cluster, the attention checks of failing syncs and of missing prices must go only by the installed plugin instances, so that no item is raised for an uninstalled one and an open one clears; while the installed plugins aren't known, both checks must leave every item as it is.

## Context

Ingest keeps the syncs of an uninstalled instance on record, and without this its item stayed open until the owner acknowledged it. An instance that is installed but not ready still counts. This requirement is exploratory, for the author to confirm or change.

## Source

Coordinator session's review of the missing-prices items, 2026-12-25