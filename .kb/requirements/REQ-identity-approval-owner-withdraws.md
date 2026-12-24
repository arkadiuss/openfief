---
title: The owner can take back an approval that wasn't used
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
semantic_text: The core must list to the owner the approvals they gave that were not used yet, and must let them withdraw one alone, or all of them as they sign out everywhere, without a passkey.
rationale: An approval stays good until it is used or expires, also after the session that gave it ends. Someone who approved by mistake, or fears their session was used, needs to see what still stands and end it. It only takes away, so it needs no signature.
origin:
  kind: agent
  ref: Independent review of the approvals at 7d5000fb and the coordinator session's brief for its findings, 2026-12-23
  recorded_at: '2026-12-23T20:30:04.489Z'
semantic_inventory:
  - claim_key: CLAIM-A5F85D10201EFB24
    claim_text: The core must list to the owner the approvals they gave that were not used yet, and must let them withdraw one alone, or all of them as they sign out everywhere, without a passkey
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 179
    subjects:
      - approval.owner_withdrawal
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 405f99ebd480afee9a944c236f9822b5c24a4d6bf4b623a648b8f7bb39020d7a
logic_claims:
  - CLAIM-A5F85D10201EFB24
id: REQ-identity-approval-owner-withdraws
type: req
---
The core must list to the owner the approvals they gave that were not used yet, and must let them withdraw one alone, or all of them as they sign out everywhere, without a passkey.

## Context

An approval stays good until it is used or expires, also after the session that gave it ends. Someone who approved by mistake, or fears their session was used, needs to see what still stands and end it. It only takes away, so it needs no signature.

## Source

> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change.

D-244, docs/DESIGN.md.