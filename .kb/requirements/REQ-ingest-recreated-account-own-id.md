---
title: A new account with a deleted one's name is a new account
status: open
firmness: default
tags:
  - ingest
  - decision:D-120
origin:
  kind: agent
  ref: Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day
  recorded_at: '2026-12-29T18:46:41.779Z'
rationale: You can create a new one with the same name.
semantic_text: An account created with the name of a deleted account must get an ID no account had before; a change of an account deleted meanwhile must store nothing.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4e43dc9477645d67261c60dce632632ce7cbe1a947064dbbdb67dfa76c337473
semantic_inventory:
  - claim_key: CLAIM-E16D4502F0266EC7
    claim_text: An account created with the name of a deleted account must get an ID no account had before
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 90
    subjects:
      - ingest.recreated_account
  - claim_key: CLAIM-3EAF9016050727AB
    claim_text: a change of an account deleted meanwhile must store nothing
    role: normative
    status: ontology_gap
    span:
      start: 92
      end: 151
    subjects:
      - ingest.recreated_account
logic_claims:
  - CLAIM-E16D4502F0266EC7
  - CLAIM-3EAF9016050727AB
id: REQ-ingest-recreated-account-own-id
type: req
---
An account created with the name of a deleted account must get an ID no account had before; a change of an account deleted meanwhile must store nothing.

## Context

The author's sentence asks for the same name to work. Transaction keys are scoped by account ID, so an ID of its own keeps the two histories apart.

## Source

Author's decision of 2026-12-29, given to the coordinator session, that an account whose lots are all deleted is removed and the log is kept, with the coordinator session's brief of the same day.