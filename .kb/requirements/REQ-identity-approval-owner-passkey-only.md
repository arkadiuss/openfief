---
title: Only the owner, in an owner session with a passkey that works, approves
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
semantic_text: The core must approve a request only in a live owner session on an allowed origin, with a passkey of the owner that is enabled and of that origin's host, and with the owner verified by the device; denying needs the owner session alone.
rationale: 'D-244 puts approvals in an owner session with a passkey signature, so a script token, a viewer, a demo session, a plugin or an agent has no way to approve. User verification, the counter rule and a denial with no passkey are the agent''s choices: a denial leaves things as they are.'
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T17:32:47.019Z'
semantic_inventory:
  - claim_key: CLAIM-4431D406F8779959
    claim_text: The core must approve a request only in a live owner session on an allowed origin, with a passkey of the owner that is enabled and of that origin's host, and with the owner verified by the device
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 195
    subjects:
      - approval.approver
  - claim_key: CLAIM-FE6117C904B14F2F
    claim_text: denying needs the owner session alone
    role: descriptive
    status: missing
    span:
      start: 197
      end: 234
    subjects:
      - approval.approver
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 96cc96e1f09aca408737a4fd418ff2d27f3d820e1436c986ebf959865438cf2d
logic_claims:
  - CLAIM-4431D406F8779959
  - CLAIM-FE6117C904B14F2F
id: REQ-identity-approval-owner-passkey-only
type: req
---
The core must approve a request only in a live owner session on an allowed origin, with a passkey of the owner that is enabled and of that origin's host, and with the owner verified by the device; denying needs the owner session alone.

## Context

D-244 puts approvals in an owner session with a passkey signature, so a script token, a viewer, a demo session, a plugin or an agent has no way to approve. User verification, the counter rule and a denial with no passkey are the agent's choices: a denial leaves things as they are.

## Source

> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change.

D-244, docs/DESIGN.md.