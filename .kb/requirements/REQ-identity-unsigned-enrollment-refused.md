---
title: A call that adds an owner passkey or issues an enrollment link with a session alone, as a UI from before the signature makes it, must fail with FAILED_PRECONDITION and a message to update the UI, however recent the session's passkey check, and store nothing.
status: open
semantic_text: A call that adds an owner passkey or issues an enrollment link with a session alone, as a UI from before the signature makes it, must fail with FAILED_PRECONDITION and a message to update the UI, however recent the session's passkey check, and store nothing.
firmness: exploratory
origin:
  kind: agent
  ref: Author decision D-183 as reworded in docs/DESIGN.md (2fed043f), with the coordinator session's brief for the enrolment signature, 2026-12-23
  recorded_at: '2026-12-23T20:33:57.732Z'
semantic_inventory:
  - claim_key: CLAIM-EAD1AA661FDAC6BC
    claim_text: A call that adds an owner passkey or issues an enrollment link with a session alone, as a UI from before the signature makes it, must fail with FAILED_PRECONDITION and a message to update the UI, however recent the session's passkey check, and store nothing
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 257
    subjects:
      - identity.unsigned_enrollment_calls
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 11dbfbe265f32ec24f73a23ca6571347fb3950e665e983b20bb58c171ee90d6e
logic_claims:
  - CLAIM-EAD1AA661FDAC6BC
id: REQ-identity-unsigned-enrollment-refused
type: req
---
A call that adds an owner passkey or issues an enrollment link with a session alone, as a UI from before the signature makes it, must fail with FAILED_PRECONDITION and a message to update the UI, however recent the session's passkey check, and store nothing.

## Context

The core is upgraded before the built-in UI, so an older UI meets a newer core in every upgrade.

## Source

> Neither a stolen session nor a compromised page can then add a way in without the owner's tap.

docs/DESIGN.md, D-183, with the coordinator's brief.