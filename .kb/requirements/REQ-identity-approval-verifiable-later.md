---
title: An approval keeps what verifies its signature without the browser
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
semantic_text: An approval must keep the assertion, the nonce, the origin, the credential's ID and the public key as it was, so that its signature can be verified later from the record alone, also after the passkey was removed.
rationale: The signature is the proof that the owner approved this content; a proof that needs a passkey still enrolled would be lost with it. Asked for by the coordinator session's brief. The kept key's tie to the owner rests on the check made at approval and the audit entry.
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T17:32:51.193Z'
semantic_inventory:
  - claim_key: CLAIM-A01FA79F2EE02B2A
    claim_text: An approval must keep the assertion, the nonce, the origin, the credential's ID and the public key as it was, so that its signature can be verified later from the record alone, also after the passkey was removed
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 211
    subjects:
      - approval.evidence
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: bb338ff9912d97f21a65ea1053a383bf3cde507673bb7becc1b3f9a050c461e2
logic_claims:
  - CLAIM-A01FA79F2EE02B2A
id: REQ-identity-approval-verifiable-later
type: req
---
An approval must keep the assertion, the nonce, the origin, the credential's ID and the public key as it was, so that its signature can be verified later from the record alone, also after the passkey was removed.

## Context

The signature is the proof that the owner approved this content; a proof that needs a passkey still enrolled would be lost with it. Asked for by the coordinator session's brief. The kept key's tie to the owner rests on the check made at approval and the audit entry.

## Source

> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change.

D-244, docs/DESIGN.md.