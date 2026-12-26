---
title: Removing a passkey notes only what may still be undone
status: open
firmness: exploratory
tags:
  - identity
  - approvals
semantic_text: For a kind of approval whose context can tell which used approvals may not have been acted on, the removal of a passkey, and a sign-out everywhere that takes the approvals back, must note only those to be taken back, and must note every used one when the context can't tell; neither may fail for it.
rationale: An owner approves orders without end, and the note is made in the transaction of the removal or the sign-out, which may have to shut out a thief at once.
origin:
  kind: agent
  ref: Coordinator session's brief after the review of the approvals of fiefs and orders, 2026-12-25
  recorded_at: '2026-12-25T17:21:25.644Z'
semantic_inventory:
  - claim_key: CLAIM-975F176AA178B9EF
    claim_text: For a kind of approval whose context can tell which used approvals may not have been acted on, the removal of a passkey, and a sign-out everywhere that takes the approvals back, must note only those to be taken back, and must note every used one when the context can't tell
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 273
    subjects:
      - identity.removal_owes
  - claim_key: CLAIM-4396DDE8AD504E9E
    claim_text: neither may fail for it
    role: descriptive
    status: missing
    span:
      start: 275
      end: 298
    subjects:
      - identity.removal_owes
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: edf775219217f36321fd91c2d0122622aa257614fe42795b0bf8848308dbe798
logic_claims:
  - CLAIM-975F176AA178B9EF
  - CLAIM-4396DDE8AD504E9E
id: REQ-identity-removal-owes-unacted
type: req
---
For a kind of approval whose context can tell which used approvals may not have been acted on, the removal of a passkey, and a sign-out everywhere that takes the approvals back, must note only those to be taken back, and must note every used one when the context can't tell; neither may fail for it.

## Context

An owner approves orders without end, and the note is made in the transaction of the removal or the sign-out, which may have to shut out a thief at once.

## Source

> removing a passkey inserts a note for every order it ever approved, in the removal's own transaction, so limit it to unsent ones

Coordinator session's brief after the review of the approvals of fiefs and orders, 2026-12-25; D-276.