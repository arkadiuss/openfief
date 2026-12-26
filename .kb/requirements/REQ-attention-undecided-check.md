---
title: A check that can't say now what holds changes no attention item
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-130
  - decision:D-286
semantic_text: A check that can't say now what holds, since what it asks isn't running or hasn't looked yet, leaves its attention items as they are and fails nothing; a core says that an account's comparison with its broker is late only once it has tried to make one itself; an account the ledger doesn't have is told of only while a fief trades there; a core without trading leaves the items for unchecked drawdown limits, for unjudged days and for intents that nothing can end, until no fief they could be about is left.
rationale: 'An item that closes while its cause stays hides it, and one that opens at every start after downtime teaches the owner to ignore it. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.'
origin:
  kind: agent
  ref: Author decision D-246 in section 4 of docs/DESIGN.md, with the coordinator session's review of the attention items, 2026-12-26
  recorded_at: '2026-12-26T07:29:45.000Z'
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
  - claim_key: CLAIM-4A7F9748F3007032
    claim_text: a core without trading leaves the items for unchecked drawdown limits, for unjudged days and for intents that nothing can end, until no fief they could be about is left
    role: descriptive
    status: missing
    span:
      start: 338
      end: 506
    subjects:
      - attention.undecided_check
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: f178b1a6a9c86a5d192d71591bffd9f0c571968739d423f4698b10ef8eeeae5c
logic_claims:
  - CLAIM-B7C3ED1452EDC3A0
  - CLAIM-00EEEAF7FA3221D2
  - CLAIM-253023BD6BEAB2B0
  - CLAIM-4A7F9748F3007032
id: REQ-attention-undecided-check
type: req
---
A check that can't say now what holds, since what it asks isn't running or hasn't looked yet, leaves its attention items as they are and fails nothing; a core says that an account's comparison with its broker is late only once it has tried to make one itself; an account the ledger doesn't have is told of only while a fief trades there; a core without trading leaves the items for unchecked drawdown limits, for unjudged days and for intents that nothing can end, until no fief they could be about is left.

## Context

An item that closes while its cause stays hides it, and one that opens at every start after downtime teaches the owner to ignore it. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decision D-246 in section 4 of docs/DESIGN.md, with the coordinator session's review of the attention items, 2026-12-26.