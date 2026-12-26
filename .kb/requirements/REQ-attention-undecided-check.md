---
title: A check that can't say now what holds changes no attention item
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-130
  - decision:D-286
semantic_text: A check that can't say now what holds, since what it asks isn't running or hasn't looked yet, leaves its attention items as they are and fails nothing; a core says that an account's comparison with its broker is late only once it has tried to make one itself; an account the ledger doesn't have is told of only while a fief trades there; a core without trading leaves the items for unjudged days and for intents that nothing can end.
rationale: 'An item that closes while its cause stays hides it, and one that opens at every start after downtime teaches the owner to ignore it. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: The review of the joined trading and the coordinator session's brief on it, 2026-12-26
  recorded_at: '2026-12-26T05:45:28.000Z'
semantic_inventory:
  - claim_key: CLAIM-B7C3ED1452EDC3A0
    claim_text: A check that can't say now what holds, since what it asks isn't running or hasn't looked yet, leaves its attention items as they are and fails nothing
    role: normative
    status: missing
    span:
      start: 0
      end: 150
    subjects:
      - attention.undecided_check
  - claim_key: CLAIM-00EEEAF7FA3221D2
    claim_text: a core says that an account's comparison with its broker is late only once it has tried to make one itself
    role: descriptive
    status: missing
    span:
      start: 152
      end: 258
    subjects:
      - attention.undecided_check
  - claim_key: CLAIM-253023BD6BEAB2B0
    claim_text: an account the ledger doesn't have is told of only while a fief trades there
    role: descriptive
    status: missing
    span:
      start: 260
      end: 336
    subjects:
      - attention.undecided_check
  - claim_key: CLAIM-CD82239A3ACA7782
    claim_text: a core without trading leaves the items for unjudged days and for intents that nothing can end
    role: descriptive
    status: missing
    span:
      start: 338
      end: 432
    subjects:
      - attention.undecided_check
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: cf47d0cef4d56bf7c74a8593145ea4a9a7b15c6655f08004dc4582344873f279
logic_claims:
  - CLAIM-B7C3ED1452EDC3A0
  - CLAIM-00EEEAF7FA3221D2
  - CLAIM-253023BD6BEAB2B0
  - CLAIM-CD82239A3ACA7782
id: REQ-attention-undecided-check
type: req
---
A check that can't say now what holds, since what it asks isn't running or hasn't looked yet, leaves its attention items as they are and fails nothing; a core says that an account's comparison with its broker is late only once it has tried to make one itself; an account the ledger doesn't have is told of only while a fief trades there; a core without trading leaves the items for unjudged days and for intents that nothing can end.

## Context

An item that closes while its cause stays hides it, and one that opens at every start after downtime teaches the owner to ignore it. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

The review of the joined trading and the coordinator session's brief on it, 2026-12-26.