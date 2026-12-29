---
title: A deletion and a booking at the same moment lose and hide nothing
status: open
firmness: default
tags:
  - ledger
  - decision:D-120
origin:
  kind: agent
  ref: Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day
  recorded_at: '2026-12-29T18:46:34.835Z'
rationale: A race between deleting and an import or a sync must not lose or hide a transaction.
semantic_text: A deletion must wait for the transactions other changes are booking into the account and count them before it decides; the ledger must refuse a transaction or a balance assertion check for an account deleted meanwhile, with the whole import it belongs to.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 13f995602ef72064dc30670b8f5b063554e0346b5d86c3a3354938cbb4713ecc
semantic_inventory:
  - claim_key: CLAIM-119F589103087C85
    claim_text: A deletion must wait for the transactions other changes are booking into the account and count them before it decides
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 117
    subjects:
      - ledger.account_removal_order
  - claim_key: CLAIM-89F162CD38C3FA13
    claim_text: the ledger must refuse a transaction or a balance assertion check for an account deleted meanwhile, with the whole import it belongs to
    role: normative
    status: ontology_gap
    span:
      start: 119
      end: 254
    subjects:
      - ledger.account_removal_order
logic_claims:
  - CLAIM-119F589103087C85
  - CLAIM-89F162CD38C3FA13
id: REQ-ledger-account-removal-race
type: req
---
A deletion must wait for the transactions other changes are booking into the account and count them before it decides; the ledger must refuse a transaction or a balance assertion check for an account deleted meanwhile, with the whole import it belongs to.

## Context

The coordinator session asked for it with the author's decision. The database enforces it with a row lock and triggers, so no writer has to remember it.

## Source

Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day.