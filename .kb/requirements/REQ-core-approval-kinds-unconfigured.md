---
title: No kind of approval is configured while the built-in UI could approve alone
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
  - decision:D-183
semantic_text: The core must serve no kind of approval until a session that only just signed in can no longer add a passkey.
rationale: A login counts as a passkey check for five minutes (D-183), so a compromised built-in UI could enroll a passkey of its own and approve with it. Closing that is the author's to decide.
origin:
  kind: agent
  ref: Coordinator session's brief for the ends of approvals, after decision D-244, docs/DESIGN.md, 2026-12-23
  recorded_at: '2026-12-23T20:00:19.296Z'
semantic_inventory:
  - claim_key: CLAIM-10C9C474337450F9
    claim_text: The core must serve no kind of approval until a session that only just signed in can no longer add a passkey
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 108
    subjects:
      - approval.kinds
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 8f07f42a1d717a55accbb3a3d42bfb727d0c1c8bb21602366afd4f3702a62ecf
logic_claims:
  - CLAIM-10C9C474337450F9
id: REQ-core-approval-kinds-unconfigured
type: req
---
The core must serve no kind of approval until a session that only just signed in can no longer add a passkey.

## Context

A login counts as a passkey check for five minutes (D-183), so a compromised built-in UI could enroll a passkey of its own and approve with it. Closing that is the author's to decide.

## Source

> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change.

D-244, docs/DESIGN.md.