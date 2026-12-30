---
title: The core must delete an account that has no current transactions, with its bindings, broker account mappings, tax wrapper, fee rule and stored valuations, for the owner only, and refuse one that has any without changing anything.
status: open
text_ref: docs/DESIGN.md#D-120
tags:
  - strict-modeling
  - confidence:0.90
  - confidence-band:high
  - provenance:docs-design-md-d-120
  - lane:strict
semantic_text: The core must delete an account that has no current transactions, with its bindings, broker account mappings, tax wrapper, fee rule and stored valuations, for the owner only, and refuse one that has any without changing anything.
logic_claims:
  - CLAIM-4A7D5FBDAC59B793
semantic_clauses:
  - The core must delete an account that has no current transactions, with its bindings, broker account mappings, tax wrapper, fee rule and stored valuations, for the owner only, and refuse one that has any without changing anything.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f500d91f0c3a89141dff732872945022d2c46755674898b3ea9942f7b7da900a
semantic_inventory:
  - claim_key: CLAIM-4A7D5FBDAC59B793
    claim_text: The core must delete an account that has no current transactions, with its bindings, broker account mappings, tax wrapper, fee rule and stored valuations, for the owner only, and refuse one that has any without changing anything
    role: normative
    status: modeled
    span:
      start: 0
      end: 228
origin:
  kind: agent
  ref: Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day
  recorded_at: '2026-12-29T18:46:18.745Z'
id: REQ-ingest-delete-unused-account
type: req
---
The core must delete an account that has no current transactions, with its bindings, broker account mappings, tax wrapper, fee rule and stored valuations, for the owner only, and refuse one that has any without changing anything.

## Context

D-120 lets the owner delete an account with no transactions; D-18 keeps everything the ledger holds. Until 2026-12-29 any stored version or balance assertion kept an account, so one mistyped bond lot made it permanent; the author then decided that current transactions alone keep it, and that its history stays in the database. The ledger decides before the other contexts forget the account.

## Source

> The account disappears from every page, total and list, and you can create a new one with the same name. The history stays in the database. Accounts with current transactions still can't be deleted.

Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day.