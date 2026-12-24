---
title: A sign-in stores the passkey's use and the session in one transaction, and only while the passkey still works.
status: open
firmness: exploratory
tags:
  - identity
  - passkeys
semantic_text: A sign-in stores the passkey's use and the session in one transaction, and only while the passkey still works.
rationale: The second security review of approvals (2026-12-24) found that they were two transactions, so a passkey removed between them still got a session, which its removal had not seen.
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T02:06:46.336Z'
semantic_inventory:
  - claim_key: CLAIM-A829DA33A1215CA1
    claim_text: A sign-in stores the passkey's use and the session in one transaction, and only while the passkey still works
    role: descriptive
    status: missing
    span:
      start: 0
      end: 109
    subjects:
      - identity.login_transaction
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 9d833e5f6d405b287e0e2d3af189fd42f8f3593d9189cdd97867e6100206e759
logic_claims:
  - CLAIM-A829DA33A1215CA1
id: REQ-identity-login-with-use
type: req
---
A sign-in stores the passkey's use and the session in one transaction, and only while the passkey still works.

## Context

The second security review of approvals (2026-12-24) found that they were two transactions, so a passkey removed between them still got a session, which its removal had not seen.

## Source

> 11: a login's passkey use and its session in one transaction, only if the passkey still exists.

Coordinator session's brief, 2026-12-24, after the second security review (finding 11).