---
title: The read API names no deleted account
status: open
firmness: default
tags:
  - views
  - decision:D-120
origin:
  kind: agent
  ref: Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day
  recorded_at: '2026-12-29T18:46:57.284Z'
rationale: The account disappears from every page, total and list.
semantic_text: The read API must leave a deleted account out of the activity, the sync attempts and the attention items.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 93557a19bb0824916cb21c245b6f6c334340ef2c8585af8e614f3282bb3548ed
semantic_inventory:
  - claim_key: CLAIM-58CF4C7205A43FC4
    claim_text: The read API must leave a deleted account out of the activity, the sync attempts and the attention items
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 104
    subjects:
      - views.deleted_account
logic_claims:
  - CLAIM-58CF4C7205A43FC4
id: REQ-views-deleted-account-nowhere
type: req
---
The read API must leave a deleted account out of the activity, the sync attempts and the attention items.

## Context

Other contexts keep the IDs of accounts in their records of what happened, so the read side filters them as it reads.

## Source

Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day.