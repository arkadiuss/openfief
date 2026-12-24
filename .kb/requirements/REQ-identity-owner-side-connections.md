---
title: The owner's side has database connections of its own
status: open
firmness: exploratory
tags:
  - identity
  - approvals
  - sessions
semantic_text: The core must check sessions, sign in, remove passkeys and sign out over database connections that no other part of it uses.
rationale: 'The third security review of approvals (2026-12-24) found that four contexts that hang while they use an approval held every connection of a small pool, so nobody could sign in or remove a passkey. That there are three of them is the agent''s choice: one for a sign-in that hangs, one for the removal that waits for it and one for session checks.'
origin:
  kind: agent
  ref: Coordinator session's brief after the third security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T05:39:36.196Z'
semantic_inventory:
  - claim_key: CLAIM-AA027CEDB3C6CC97
    claim_text: The core must check sessions, sign in, remove passkeys and sign out over database connections that no other part of it uses
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 123
    subjects:
      - identity.owner_connections
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 67b8b60bcc99ccf1a0e1b8dab2196f3b3ce0f490e3686ea65a595b4d21a6f7eb
logic_claims:
  - CLAIM-AA027CEDB3C6CC97
id: REQ-identity-owner-side-connections
type: req
---
The core must check sessions, sign in, remove passkeys and sign out over database connections that no other part of it uses.

## Context

The third security review of approvals (2026-12-24) found that four contexts that hang while they use an approval held every connection of a small pool, so nobody could sign in or remove a passkey. That there are three of them is the agent's choice: one for a sign-in that hangs, one for the removal that waits for it and one for session checks.

## Source

> the owner's auth side (session check, login, passkey removal, sign-out) gets a small pool of its own

Coordinator session's brief, 2026-12-24, after the third security review (N1).