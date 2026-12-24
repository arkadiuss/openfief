---
title: A rule's refusal needs the passkey and the session that signed
status: open
firmness: exploratory
tags:
  - identity
  - approvals
  - decision:D-277
semantic_text: The core must not end a request as refused by a rule once the passkey that signed it is removed or the session it was signed in ended, and must then keep nothing the context wrote.
rationale: The third security review of approvals (2026-12-24) found that a refusal committed after its signer was gone, though the contract says that the transaction then rolls back. So whoever was shut out could still have a waiting request ended.
origin:
  kind: agent
  ref: Coordinator session's brief after the third security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T06:30:29.084Z'
semantic_inventory:
  - claim_key: CLAIM-C61C8FE01857F1EC
    claim_text: The core must not end a request as refused by a rule once the passkey that signed it is removed or the session it was signed in ended, and must then keep nothing the context wrote
    role: normative
    status: missing
    span:
      start: 0
      end: 179
    subjects:
      - approval.refusal_signer
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7927d8bfd5b3e7bb61f8008ceda4a0e01ea65635c1c7a0b84444288cf4007d13
logic_claims:
  - CLAIM-C61C8FE01857F1EC
id: REQ-identity-approval-refusal-stands
type: req
---
The core must not end a request as refused by a rule once the passkey that signed it is removed or the session it was signed in ended, and must then keep nothing the context wrote.

## Context

The third security review of approvals (2026-12-24) found that a refusal committed after its signer was gone, though the contract says that the transaction then rolls back. So whoever was shut out could still have a waiting request ended.

## Source

> check passkey and session in refuseByRule too

Coordinator session's brief, 2026-12-24, after the third security review (N4).