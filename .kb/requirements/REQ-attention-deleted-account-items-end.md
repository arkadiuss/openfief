---
title: Inbox items of a deleted account end
status: open
firmness: default
tags:
  - attention
  - decision:D-120
origin:
  kind: agent
  ref: Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day
  recorded_at: '2026-12-29T18:46:50.282Z'
rationale: The account disappears from every page, total and list.
semantic_text: A sweep must resolve every open or acknowledged attention item of an account the ledger no longer lists.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 9e12f20723b2e3cd7696f94335925ab00812a203cd7c2ba7bc65d81916be6245
semantic_inventory:
  - claim_key: CLAIM-445A5F72B3BBEBA3
    claim_text: A sweep must resolve every open or acknowledged attention item of an account the ledger no longer lists
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 103
    subjects:
      - attention.deleted_account_item
logic_claims:
  - CLAIM-445A5F72B3BBEBA3
id: REQ-attention-deleted-account-items-end
type: req
---
A sweep must resolve every open or acknowledged attention item of an account the ledger no longer lists.

## Context

The coordinator session's brief asks that the open items of a removed account end. Checks that push their items no longer look at a deleted account, so without this they would stay open.

## Source

Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day.