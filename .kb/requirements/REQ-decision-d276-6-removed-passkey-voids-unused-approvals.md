---
title: Removing a passkey voids every approval it signed that hasn't been applied yet; approvals already applied stand.
status: open
firmness: firm
tags:
  - approvals
  - decision:D-276
semantic_text: Removing a passkey voids every approval it signed that hasn't been applied yet; approvals already applied stand.
rationale: The author decided it on 2026-12-23. A lost or stolen passkey may have signed what the owner never saw, and an approval that waits would outlive it.
origin:
  kind: import
  ref: design-decisions:D-276#6
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-24T09:07:39.000Z'
semantic_inventory:
  - claim_key: CLAIM-5A26D1CCF845D0D1
    claim_text: Removing a passkey voids every approval it signed that hasn't been applied yet
    role: descriptive
    status: missing
    span:
      start: 0
      end: 78
    subjects:
      - approval.signing_passkey_gone
  - claim_key: CLAIM-56722997722C86EC
    claim_text: approvals already applied stand
    role: descriptive
    status: missing
    span:
      start: 80
      end: 111
    subjects:
      - approval.signing_passkey_gone
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 919f347a2ca38cae741843bc46261f636389d1b1fe37277fe8c0907fe90f8ebe
logic_claims:
  - CLAIM-5A26D1CCF845D0D1
  - CLAIM-56722997722C86EC
id: REQ-decision-d276-6-removed-passkey-voids-unused-approvals
type: req
required_evidence: asserted
text_ref: design-decisions:D-276#6
approved_by: author, 2026-12-23
---
Removing a passkey voids every approval it signed that hasn't been applied yet; approvals already applied stand.

## Context

The author decided it on 2026-12-23. A lost or stolen passkey may have signed what the owner never saw, and an approval that waits would outlive it.

## Source

> Removing a passkey voids every approval it signed that hasn't been applied yet; approvals already applied stand.

design-decisions:D-276#6, docs/DESIGN.md.