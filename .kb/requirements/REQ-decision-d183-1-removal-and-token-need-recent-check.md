---
title: Removing a passkey and creating a script token need a passkey check made in the same session within the last five minutes, not only an owner session.
status: open
semantic_text: Removing a passkey and creating a script token need a passkey check made in the same session within the last five minutes, not only an owner session.
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-183#1
origin:
  kind: import
  ref: design-decisions:D-183#1
  approved_by: author, 2026-12-23
  recorded_at: '2026-12-23T20:33:27.466Z'
approved_by: author, 2026-12-23
semantic_inventory:
  - claim_key: CLAIM-3553FA538A03A093
    claim_text: Removing a passkey and creating a script token need a passkey check made in the same session within the last five minutes, not only an owner session
    role: descriptive
    status: missing
    span:
      start: 0
      end: 148
    subjects:
      - identity.removal_and_token_check
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 0ebb7b76904c7f73ac92bbed5d36b3f34466e32688cb40383c0c0754833f8a5f
logic_claims:
  - CLAIM-3553FA538A03A093
id: REQ-decision-d183-1-removal-and-token-need-recent-check
type: req
approval_ref: the author's answer in the session of 2026-12-24, agreeing to this reason word for word
---
Removing a passkey and creating a script token need a passkey check made in the same session within the last five minutes, not only an owner session.

## Context

Reason not stated beyond the decision's own text.

## Why this changed

The old rule, REQ-identity-protected-actions-recent-passkey-check, let every one of these actions go ahead within five minutes of a passkey check, to keep a stolen session from acting for long. Signing in counts as such a check, which a review showed is too little for adding a way in, so enrolling a passkey and issuing a link now need a signature of their own. For removing a passkey and creating a script token the author kept the five-minute check, so this requirement carries on that part alone.

## Source

> Removing a passkey and creating a script token need a passkey check made in the same session within the last five minutes, not only an owner session.

docs/DESIGN.md, D-183.