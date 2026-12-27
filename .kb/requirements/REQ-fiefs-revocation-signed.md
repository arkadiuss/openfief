---
title: No fief is revoked without the owner's passkey signature of exactly it, which is kept with the fief
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-239
origin:
  kind: agent
  ref: Author decision D-239 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's revoke, 2026-12-27
  recorded_at: '2026-12-27T08:54:19.105Z'
semantic_text: Whatever revokes a fief refuses a revocation that lacks a part of the owner's passkey signature or that names another fief, the store included; the signature is stored in the transaction that revokes the fief and is never changed or deleted; one signature revokes one fief once; no part of a signature is written to a log.
rationale: A check only at the door would leave every later caller able to end a fief for good, and a signature that is kept can be verified later, when its passkey may be gone.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a15dfa59b3e8596db0cb73fa44bae57b25a169e8553afca1f64a89bbbee9474b
semantic_inventory:
  - claim_key: CLAIM-71F6903500AFA1CC
    claim_text: Whatever revokes a fief refuses a revocation that lacks a part of the owner's passkey signature or that names another fief, the store included
    role: descriptive
    status: missing
    span:
      start: 0
      end: 142
    subjects:
      - fiefs.revocation_signature
  - claim_key: CLAIM-60D7541063DAB0C4
    claim_text: the signature is stored in the transaction that revokes the fief and is never changed or deleted
    role: descriptive
    status: missing
    span:
      start: 144
      end: 240
    subjects:
      - fiefs.revocation_signature
  - claim_key: CLAIM-C2A1551B7EAE59EA
    claim_text: one signature revokes one fief once
    role: descriptive
    status: missing
    span:
      start: 242
      end: 277
    subjects:
      - fiefs.revocation_signature
  - claim_key: CLAIM-452AFC4940F6020F
    claim_text: no part of a signature is written to a log
    role: descriptive
    status: missing
    span:
      start: 279
      end: 321
    subjects:
      - fiefs.revocation_signature
logic_claims:
  - CLAIM-71F6903500AFA1CC
  - CLAIM-60D7541063DAB0C4
  - CLAIM-C2A1551B7EAE59EA
  - CLAIM-452AFC4940F6020F
id: REQ-fiefs-revocation-signed
type: req
---
Whatever revokes a fief refuses a revocation that lacks a part of the owner's passkey signature or that names another fief, the store included; the signature is stored in the transaction that revokes the fief and is never changed or deleted; one signature revokes one fief once; no part of a signature is written to a log.

## Context

A check only at the door would leave every later caller able to end a fief for good, and a signature that is kept can be verified later, when its passkey may be gone. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decision D-239 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's revoke, 2026-12-27.