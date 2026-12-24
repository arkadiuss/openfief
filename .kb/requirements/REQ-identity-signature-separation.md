---
title: A signature of the owner's is good for one thing
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-183
  - decision:D-244
semantic_text: The core must refuse a signature of an approval as one of a new passkey or a link, and a signature of a new passkey or a link as one of an approval.
rationale: The device's prompt names only the site, so what a signature is for must be in what is signed. The coordinator session asked for the check in both directions.
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decisions D-244 and D-276, docs/DESIGN.md at 9c839c5b, 2026-12-23
  recorded_at: '2026-12-24T00:06:29.048Z'
semantic_inventory:
  - claim_key: CLAIM-57CFF9673B8C71EB
    claim_text: The core must refuse a signature of an approval as one of a new passkey or a link, and a signature of a new passkey or a link as one of an approval
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 147
    subjects:
      - owner_signature.separation
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5a2905c6ba7181a4a810b5d12483feef67eb6e06759926ec3177dd85177a1f7c
logic_claims:
  - CLAIM-57CFF9673B8C71EB
id: REQ-identity-signature-separation
type: req
---
The core must refuse a signature of an approval as one of a new passkey or a link, and a signature of a new passkey or a link as one of an approval.

## Context

The device's prompt names only the site, so what a signature is for must be in what is signed. The coordinator session asked for the check in both directions.

## Source

> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change.

D-244, docs/DESIGN.md.