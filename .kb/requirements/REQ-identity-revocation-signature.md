---
title: A passkey signature revokes exactly the fief it was asked for, once
status: open
firmness: exploratory
tags:
  - identity
  - decision:D-239
origin:
  kind: agent
  ref: Author decision D-239 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's revoke, 2026-12-27
  recorded_at: '2026-12-27T08:54:25.578Z'
semantic_text: The owner's passkey signs the fief to revoke, the owner session, the origin, the expiry and a random nonce; a signature of another fief, session or origin, one of a kill, one used before or expired, and one by a passkey removed meanwhile revoke nothing; the fief revoked is the one that was asked for when the signature began; a viewer and a demo session can't begin a revocation; a signature whose use of the passkey can't be stored revokes nothing.
rationale: Revoking can't be undone, so neither a stolen session nor a signature given for something else may do it.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8a9baab8e23d9cd06847393e8e21e83779ef2934ffcda03329225dd623ba6428
semantic_inventory:
  - claim_key: CLAIM-889D8BB02FA489C6
    claim_text: The owner's passkey signs the fief to revoke, the owner session, the origin, the expiry and a random nonce
    role: descriptive
    status: missing
    span:
      start: 0
      end: 106
    subjects:
      - identity.revocation_signature
  - claim_key: CLAIM-1AEBAA5D9DCE7718
    claim_text: a signature of another fief, session or origin, one of a kill, one used before or expired, and one by a passkey removed meanwhile revoke nothing
    role: normative
    status: ontology_gap
    span:
      start: 108
      end: 252
    subjects:
      - identity.revocation_signature
  - claim_key: CLAIM-946F0A726BE2886E
    claim_text: the fief revoked is the one that was asked for when the signature began
    role: normative
    status: ontology_gap
    span:
      start: 254
      end: 325
    subjects:
      - identity.revocation_signature
  - claim_key: CLAIM-1A70213AEEFD98C8
    claim_text: a viewer and a demo session can't begin a revocation
    role: normative
    status: missing
    span:
      start: 327
      end: 379
    subjects:
      - identity.revocation_signature
  - claim_key: CLAIM-3417FD32BCB5A5D2
    claim_text: a signature whose use of the passkey can't be stored revokes nothing
    role: normative
    status: missing
    span:
      start: 381
      end: 449
    subjects:
      - identity.revocation_signature
logic_claims:
  - CLAIM-889D8BB02FA489C6
  - CLAIM-1AEBAA5D9DCE7718
  - CLAIM-946F0A726BE2886E
  - CLAIM-1A70213AEEFD98C8
  - CLAIM-3417FD32BCB5A5D2
id: REQ-identity-revocation-signature
type: req
---
The owner's passkey signs the fief to revoke, the owner session, the origin, the expiry and a random nonce; a signature of another fief, session or origin, one of a kill, one used before or expired, and one by a passkey removed meanwhile revoke nothing; the fief revoked is the one that was asked for when the signature began; a viewer and a demo session can't begin a revocation; a signature whose use of the passkey can't be stored revokes nothing.

## Context

Revoking can't be undone, so neither a stolen session nor a signature given for something else may do it. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decision D-239 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's revoke, 2026-12-27.