---
title: Removing a passkey notes only what may still be undone
status: open
firmness: exploratory
tags:
  - identity
  - approvals
semantic_text: For a kind of approval whose context can tell which used approvals may not have been acted on, the removal of a passkey must note only those to be taken back, and must note every used one when the context can't tell; the removal must not fail for it.
rationale: An owner approves orders without end, and the note is made in the removal's own transaction, which may have to shut out a thief at once.
origin:
  kind: agent
  ref: Coordinator session's brief after the review of the approvals of fiefs and orders, 2026-12-25
  recorded_at: '2026-12-25T17:21:25.644Z'
semantic_inventory:
  - claim_key: CLAIM-7ABB9E22D80B0276
    claim_text: For a kind of approval whose context can tell which used approvals may not have been acted on, the removal of a passkey must note only those to be taken back
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 157
    subjects:
      - identity.removal_owes
  - claim_key: CLAIM-BA7A623100E5E98B
    claim_text: must note every used one when the context can't tell
    role: normative
    status: ontology_gap
    span:
      start: 163
      end: 215
    subjects:
      - identity.removal_owes
  - claim_key: CLAIM-AFF1D8677FAFEEF9
    claim_text: the removal must not fail for it
    role: normative
    status: missing
    span:
      start: 217
      end: 249
    subjects:
      - identity.removal_owes
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 92335366073e8016b3984960e1cd85cafffc49dbe678d0cb28bd95b05b2c4b3a
logic_claims:
  - CLAIM-7ABB9E22D80B0276
  - CLAIM-BA7A623100E5E98B
  - CLAIM-AFF1D8677FAFEEF9
id: REQ-identity-removal-owes-unacted
type: req
---
For a kind of approval whose context can tell which used approvals may not have been acted on, the removal of a passkey must note only those to be taken back, and must note every used one when the context can't tell; the removal must not fail for it.

## Context

An owner approves orders without end, and the note is made in the removal's own transaction, which may have to shut out a thief at once.

## Source

> removing a passkey inserts a note for every order it ever approved, in the removal's own transaction, so limit it to unsent ones

Coordinator session's brief after the review of the approvals of fiefs and orders, 2026-12-25; D-276.