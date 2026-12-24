---
title: 'The challenge a passkey signs to add another passkey or issue an enrollment link must cover, under a label of its own kind, everything the signature allows, the session and a nonce the core made: for a passkey its credential ID, public key, name and host, for a link its kind, origin, expiry and a viewer''s name and grants; the signature needs user verification, works once, in the session that began it and for five minutes at most, and counts as no passkey check.'
status: open
semantic_text: 'The challenge a passkey signs to add another passkey or issue an enrollment link must cover, under a label of its own kind, everything the signature allows, the session and a nonce the core made: for a passkey its credential ID, public key, name and host, for a link its kind, origin, expiry and a viewer''s name and grants; the signature needs user verification, works once, in the session that began it and for five minutes at most, and counts as no passkey check.'
firmness: exploratory
origin:
  kind: agent
  ref: Author decision D-183 as reworded in docs/DESIGN.md (2fed043f), with the coordinator session's brief for the enrolment signature, 2026-12-23
  recorded_at: '2026-12-23T20:33:54.245Z'
semantic_inventory:
  - claim_key: CLAIM-F41AE4BAF32C7F2A
    claim_text: 'The challenge a passkey signs to add another passkey or issue an enrollment link must cover, under a label of its own kind, everything the signature allows, the session and a nonce the core made: for a passkey its credential ID, public key, name and host, for a link its kind, origin, expiry and a viewer''s name and grants'
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 322
    subjects:
      - identity.signed_enrollment
  - claim_key: CLAIM-472CAB79D214E7AB
    claim_text: the signature needs user verification, works once, in the session that began it and for five minutes at most, and counts as no passkey check
    role: descriptive
    status: missing
    span:
      start: 324
      end: 464
    subjects:
      - identity.signed_enrollment
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 27e04ed3962795ecf14769d640b8c62bd4b70fbcd08b659e0526fd9afa4ecf10
logic_claims:
  - CLAIM-F41AE4BAF32C7F2A
  - CLAIM-472CAB79D214E7AB
id: REQ-identity-signed-enrollment-challenge
type: req
---
The challenge a passkey signs to add another passkey or issue an enrollment link must cover, under a label of its own kind, everything the signature allows, the session and a nonce the core made: for a passkey its credential ID, public key, name and host, for a link its kind, origin, expiry and a viewer's name and grants; the signature needs user verification, works once, in the session that began it and for five minutes at most, and counts as no passkey check.

## Context

A page chooses what it shows and which options it hands the device, but the core derives the challenge from what it keeps, so a signature for one thing verifies for nothing else. The encoding follows the approvals branch's, with other labels.

## Source

> Enrolling an owner passkey and issuing an enrollment link need more, since signing in counts as that check: a signature by a passkey the owner already has, bound to that exact new key, or to that link and its hostname.

docs/DESIGN.md, D-183. The encoding and the times are the agent's choices.