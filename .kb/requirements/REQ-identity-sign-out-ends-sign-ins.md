---
title: Signing out everywhere ends the sign-ins under way
status: open
firmness: exploratory
tags:
  - identity
  - sessions
  - decision:D-183
semantic_text: Signing out everywhere must also end the session of a login or an enrollment link that was under way, and a sign-in that hangs must not keep it waiting for more than a few seconds.
rationale: The third security review of approvals (2026-12-24) found that a session stored and not yet committed was invisible to the sign-out and outlived it, so whoever signed in at that moment stayed in. How it waits, with a lock on both tables, and the five seconds are the agent's design.
origin:
  kind: agent
  ref: Coordinator session's brief after the third security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T05:22:22.911Z'
semantic_inventory:
  - claim_key: CLAIM-B6D9A86350445FBB
    claim_text: Signing out everywhere must also end the session of a login or an enrollment link that was under way
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 100
    subjects:
      - identity.sign_in_under_way
  - claim_key: CLAIM-2AAB6698193EFCF5
    claim_text: a sign-in that hangs must not keep it waiting for more than a few seconds
    role: normative
    status: missing
    span:
      start: 106
      end: 179
    subjects:
      - identity.sign_in_under_way
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 0e8a3b59d25cf2032ddecd7137371db16e5c7588d8a34fbff338aa41fe48367e
logic_claims:
  - CLAIM-B6D9A86350445FBB
  - CLAIM-2AAB6698193EFCF5
id: REQ-identity-sign-out-ends-sign-ins
type: req
---
Signing out everywhere must also end the session of a login or an enrollment link that was under way, and a sign-in that hangs must not keep it waiting for more than a few seconds.

## Context

The third security review of approvals (2026-12-24) found that a session stored and not yet committed was invisible to the sign-out and outlived it, so whoever signed in at that moment stayed in. How it waits, with a lock on both tables, and the five seconds are the agent's design.

## Source

> a login or link use under way survives sign-out everywhere

Coordinator session's brief, 2026-12-24, after the third security review (N3).