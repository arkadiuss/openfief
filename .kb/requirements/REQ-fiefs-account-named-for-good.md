---
title: A fief names one account of its sleeve, set when it is proposed or approved, and the owner's approval always names it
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
  recorded_at: '2026-12-24T08:57:53.395Z'
semantic_text: A fief names one account of its sleeve, set when it is proposed or approved, and the owner's approval always names it; the only account that can take the fief is filled in, the owner picks one of several, and with none the fief is refused; an account can take a fief when its trading connection allows the fief's mode; no change of a fief, not even a voided approval, gives it another account; a fief stored before accounts were keeps none while it is proposed or over, and an open one stops the migration.
rationale: The owner signs which account's money an agent may trade (D-285), so nothing may pick or change it for them.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 6a6c64daebd5dae2c0865092e4c5e033a74678b89a89087f056bce5eaeafd07d
semantic_inventory:
  - claim_key: CLAIM-C61DF8BE8E9FF2E3
    claim_text: A fief names one account of its sleeve, set when it is proposed or approved, and the owner's approval always names it
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 117
    subjects:
      - fiefs.fief_account
  - claim_key: CLAIM-F268F98C8A27049C
    claim_text: the only account that can take the fief is filled in, the owner picks one of several, and with none the fief is refused
    role: normative
    status: ontology_gap
    span:
      start: 119
      end: 238
    subjects:
      - fiefs.fief_account
  - claim_key: CLAIM-600AA5E840BD1DC3
    claim_text: an account can take a fief when its trading connection allows the fief's mode
    role: normative
    status: ontology_gap
    span:
      start: 240
      end: 317
    subjects:
      - fiefs.fief_account
  - claim_key: CLAIM-37B00FE35C30A678
    claim_text: no change of a fief, not even a voided approval, gives it another account
    role: descriptive
    status: missing
    span:
      start: 319
      end: 392
    subjects:
      - fiefs.fief_account
  - claim_key: CLAIM-A4DCA86D78C1CE4E
    claim_text: a fief stored before accounts were keeps none while it is proposed or over, and an open one stops the migration
    role: normative
    status: ontology_gap
    span:
      start: 394
      end: 505
    subjects:
      - fiefs.fief_account
logic_claims:
  - CLAIM-C61DF8BE8E9FF2E3
  - CLAIM-F268F98C8A27049C
  - CLAIM-600AA5E840BD1DC3
  - CLAIM-37B00FE35C30A678
  - CLAIM-A4DCA86D78C1CE4E
id: REQ-fiefs-account-named-for-good
type: req
---
A fief names one account of its sleeve, set when it is proposed or approved, and the owner's approval always names it; the only account that can take the fief is filled in, the owner picks one of several, and with none the fief is refused; an account can take a fief when its trading connection allows the fief's mode; no change of a fief, not even a voided approval, gives it another account; a fief stored before accounts were keeps none while it is proposed or over, and an open one stops the migration.

## Context

The owner signs which account's money an agent may trade (D-285), so nothing may pick or change it for them. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-161, D-238, D-244, D-269 and D-285 in section 4 of docs/DESIGN.md, with the coordinator session's brief on a fief's account, 2026-12-24.