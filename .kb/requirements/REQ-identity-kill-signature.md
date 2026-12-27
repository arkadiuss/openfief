---
title: A passkey signature kills exactly what it was asked for, once
status: open
firmness: exploratory
tags:
  - identity
  - decision:D-248
  - decision:D-275
origin:
  kind: agent
  ref: Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26
  recorded_at: '2026-12-26T18:23:27.053Z'
semantic_text: The owner's passkey signs what is killed, the owner session, the origin, the expiry and a random nonce; a signature of another scope, session or origin, one used before or expired, and one by a passkey removed meanwhile kill nothing; what is killed is the scope that was asked for when the signature began; a viewer and a demo session can't begin a kill; a kill whose signature is verified goes on when the passkey's use can't be stored.
rationale: A stolen session, or a signature given for something else, must not stop the owner's agents, and a database that fails must not keep a verified kill from the broker.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 4513aeb06e3841182f29e6b349f0b831d8ab3017d6bdeae0279f0c0261becea7
semantic_inventory:
  - claim_key: CLAIM-2038A0DC0F1E93F4
    claim_text: The owner's passkey signs what is killed, the owner session, the origin, the expiry and a random nonce
    role: descriptive
    status: missing
    span:
      start: 0
      end: 102
    subjects:
      - identity.kill_signature
  - claim_key: CLAIM-EEE3ACA85A9CBFB9
    claim_text: a signature of another scope, session or origin, one used before or expired, and one by a passkey removed meanwhile kill nothing
    role: normative
    status: ontology_gap
    span:
      start: 104
      end: 232
    subjects:
      - identity.kill_signature
  - claim_key: CLAIM-F71A309483A3F9F5
    claim_text: what is killed is the scope that was asked for when the signature began
    role: normative
    status: ontology_gap
    span:
      start: 234
      end: 305
    subjects:
      - identity.kill_signature
  - claim_key: CLAIM-E2A68A10416CB3FC
    claim_text: a viewer and a demo session can't begin a kill
    role: normative
    status: missing
    span:
      start: 307
      end: 353
    subjects:
      - identity.kill_signature
  - claim_key: CLAIM-88740FFB0BCEF16C
    claim_text: a kill whose signature is verified goes on when the passkey's use can't be stored
    role: normative
    status: ontology_gap
    span:
      start: 355
      end: 436
    subjects:
      - identity.kill_signature
logic_claims:
  - CLAIM-2038A0DC0F1E93F4
  - CLAIM-EEE3ACA85A9CBFB9
  - CLAIM-F71A309483A3F9F5
  - CLAIM-E2A68A10416CB3FC
  - CLAIM-88740FFB0BCEF16C
id: REQ-identity-kill-signature
type: req
---
The owner's passkey signs what is killed, the owner session, the origin, the expiry and a random nonce; a signature of another scope, session or origin, one used before or expired, and one by a passkey removed meanwhile kill nothing; what is killed is the scope that was asked for when the signature began; a viewer and a demo session can't begin a kill; a kill whose signature is verified goes on when the passkey's use can't be stored.

## Context

A stolen session, or a signature given for something else, must not stop the owner's agents, and a database that fails must not keep a verified kill from the broker. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decision D-275 in section 4 of docs/DESIGN.md with the coordinator session's brief on the owner's kills, 2026-12-26.