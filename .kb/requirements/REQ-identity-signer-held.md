---
title: What the owner signed is stored only while the passkey and the session stand
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-183
  - decision:D-244
semantic_text: The core must store what the owner signed only if, as it commits, the passkey that signed still works and has not been used since, and the session has not been revoked.
rationale: Approvals held both already and enrollments held neither, so a sign-out at that moment could still let a new passkey in. The coordinator session asked for one check, the stricter.
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-24T00:06:31.944Z'
semantic_inventory:
  - claim_key: CLAIM-6BBDD1B3112999F3
    claim_text: The core must store what the owner signed only if, as it commits, the passkey that signed still works and has not been used since, and the session has not been revoked
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 167
    subjects:
      - owner_signature.hold
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 293ab6ee806bb5a7f9e02b7200d26d369c227597a11d02ee5be15bb3248670f9
logic_claims:
  - CLAIM-6BBDD1B3112999F3
id: REQ-identity-signer-held
type: req
---
The core must store what the owner signed only if, as it commits, the passkey that signed still works and has not been used since, and the session has not been revoked.

## Context

Approvals held both already and enrollments held neither, so a sign-out at that moment could still let a new passkey in. The coordinator session asked for one check, the stricter.

## Source

> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change.

D-244, docs/DESIGN.md.