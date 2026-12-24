---
title: A fief names one account of its sleeve, set by the owner's approval, which always names it, or by a proposal that names one
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-161
  - decision:D-244
  - decision:D-269
  - decision:D-285
origin:
  kind: agent
  ref: Author decisions D-161, D-238, D-244, D-269 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's account, 2026-12-24
  recorded_at: '2026-12-24T10:48:22.696Z'
semantic_text: A fief names one account of its sleeve, set by the owner's approval, which always names it, or by a proposal that names one; the approval form fills in the only account that can take the fief, the owner picks one of several, and with none the fief is refused; an account can take a fief when its trading connection allows the fief's mode; no change of a fief, not even a voided approval, gives it another account; a fief stored before accounts were keeps none while it is proposed or over, and an open one stops the migration.
rationale: The owner signs which account's money an agent may trade (D-285), so nothing may pick or change it for them.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 65b57d7e263b3dcf6e04b540151b7ef75dfef7ddcad50e925ac4449a71100cca
semantic_inventory:
  - claim_key: CLAIM-80D69AC8E2ED62FB
    claim_text: A fief names one account of its sleeve, set by the owner's approval, which always names it, or by a proposal that names one
    role: descriptive
    status: missing
    span:
      start: 0
      end: 123
    subjects:
      - fiefs.fief_account
  - claim_key: CLAIM-A4925A38E8F1F53A
    claim_text: the approval form fills in the only account that can take the fief, the owner picks one of several, and with none the fief is refused
    role: normative
    status: ontology_gap
    span:
      start: 125
      end: 258
    subjects:
      - fiefs.fief_account
  - claim_key: CLAIM-600AA5E840BD1DC3
    claim_text: an account can take a fief when its trading connection allows the fief's mode
    role: normative
    status: ontology_gap
    span:
      start: 260
      end: 337
    subjects:
      - fiefs.fief_account
  - claim_key: CLAIM-37B00FE35C30A678
    claim_text: no change of a fief, not even a voided approval, gives it another account
    role: descriptive
    status: missing
    span:
      start: 339
      end: 412
    subjects:
      - fiefs.fief_account
  - claim_key: CLAIM-A4DCA86D78C1CE4E
    claim_text: a fief stored before accounts were keeps none while it is proposed or over, and an open one stops the migration
    role: normative
    status: ontology_gap
    span:
      start: 414
      end: 525
    subjects:
      - fiefs.fief_account
logic_claims:
  - CLAIM-80D69AC8E2ED62FB
  - CLAIM-A4925A38E8F1F53A
  - CLAIM-600AA5E840BD1DC3
  - CLAIM-37B00FE35C30A678
  - CLAIM-A4DCA86D78C1CE4E
id: REQ-fiefs-account-named-for-good
type: req
---
A fief names one account of its sleeve, set by the owner's approval, which always names it, or by a proposal that names one; the approval form fills in the only account that can take the fief, the owner picks one of several, and with none the fief is refused; an account can take a fief when its trading connection allows the fief's mode; no change of a fief, not even a voided approval, gives it another account; a fief stored before accounts were keeps none while it is proposed or over, and an open one stops the migration.

## Context

The owner signs which account's money an agent may trade (D-285), so nothing may pick or change it for them. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-161, D-238, D-244, D-269 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's account, 2026-12-24.