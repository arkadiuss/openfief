---
title: Removing a passkey and signing out everywhere must wait for no context that holds an approval, and a change made with an approval must not commit once its passkey was removed or the owner took every approval back.
status: open
firmness: exploratory
tags:
  - identity
  - approvals
  - passkeys
semantic_text: Removing a passkey and signing out everywhere must wait for no context that holds an approval, and a change made with an approval must not commit once its passkey was removed or the owner took every approval back.
rationale: The second security review of approvals (2026-12-24) found that a context that hung while it used an approval held up the removal of a stolen passkey, the sign-out and every login. That the database checks it again at the commit is the agent's design.
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T03:51:16.356Z'
semantic_inventory:
  - claim_key: CLAIM-169F0E53539B4140
    claim_text: Removing a passkey and signing out everywhere must wait for no context that holds an approval, and a change made with an approval must not commit once its passkey was removed or the owner took every approval back
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 212
    subjects:
      - identity.shutting_out
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 5eeeb97dea88008c1d27137d6893976bde117356839877d17b3a88e3ac5256b6
logic_claims:
  - CLAIM-169F0E53539B4140
id: REQ-identity-shut-out-waits-for-none
type: req
---
Removing a passkey and signing out everywhere must wait for no context that holds an approval, and a change made with an approval must not commit once its passkey was removed or the owner took every approval back.

## Context

The second security review of approvals (2026-12-24) found that a context that hung while it used an approval held up the removal of a stolen passkey, the sign-out and every login. That the database checks it again at the commit is the agent's design.

## Source

> passkey removal and sign-out commit first and wait for no consumer, and Use refuses an approval whose passkey is gone or whose session round was ended.

Coordinator session's brief, 2026-12-24, after the second security review (finding 2).