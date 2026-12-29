---
title: A deleted account with history leaves every list, and the log keeps it
status: open
firmness: default
tags:
  - ledger
  - decision:D-120
  - decision:D-18
origin:
  kind: agent
  ref: Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day
  recorded_at: '2026-12-29T18:46:27.822Z'
rationale: The history stays in the database, and the account disappears from every page, total and list.
semantic_text: The ledger must keep every transaction version and balance assertion check of an account the owner deletes; a deleted account must be in no list or answer of the ledger; the whole-log check must count the versions of deleted accounts apart from those of the others; only a current transaction must keep an account from being deleted.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 1d6555332a0aceecc217c5ba1e99ca6c7533ce78749c234946549dcbe1b34725
semantic_inventory:
  - claim_key: CLAIM-D20F7B010777C374
    claim_text: The ledger must keep every transaction version and balance assertion check of an account the owner deletes
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 106
    subjects:
      - ledger.removed_account
  - claim_key: CLAIM-F08A4E0303EC0EF3
    claim_text: a deleted account must be in no list or answer of the ledger
    role: normative
    status: ontology_gap
    span:
      start: 108
      end: 168
    subjects:
      - ledger.removed_account
  - claim_key: CLAIM-FCC17C4EDFE57AC0
    claim_text: the whole-log check must count the versions of deleted accounts apart from those of the others
    role: exception
    status: ontology_gap
    span:
      start: 170
      end: 264
    subjects:
      - ledger.removed_account
  - claim_key: CLAIM-9DE11E826F830DB5
    claim_text: only a current transaction must keep an account from being deleted
    role: normative
    status: ontology_gap
    span:
      start: 266
      end: 332
    subjects:
      - ledger.removed_account
logic_claims:
  - CLAIM-D20F7B010777C374
  - CLAIM-F08A4E0303EC0EF3
  - CLAIM-FCC17C4EDFE57AC0
  - CLAIM-9DE11E826F830DB5
id: REQ-ledger-removed-account-keeps-log
type: req
---
The ledger must keep every transaction version and balance assertion check of an account the owner deletes; a deleted account must be in no list or answer of the ledger; the whole-log check must count the versions of deleted accounts apart from those of the others; only a current transaction must keep an account from being deleted.

## Context

The author decided it after a mistyped lot had made an account permanent. A balance assertion check compares a stated balance with the transactions, so with none left it checks nothing and does not keep the account: that part is the implementation agent's reading, for the author to confirm.

## Source

Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day.