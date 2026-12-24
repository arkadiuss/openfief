---
title: Removing a passkey, and signing out everywhere, cancel every unused enrollment link for a passkey of the owner's that a session issued, in the same transaction.
status: open
firmness: exploratory
tags:
  - identity
  - passkeys
semantic_text: Removing a passkey, and signing out everywhere, cancel every unused enrollment link for a passkey of the owner's that a session issued, in the same transaction; removing a passkey also cancels the viewer invitations that passkey signed, and the command line's links stay.
rationale: The second security review of approvals (2026-12-24) found that a link issued with a stolen session and one tap survived both, and let its holder back in for up to a day. An invitation lets nobody act as the owner, so it ends only with the passkey that signed it. The command line's link is issued outside any session and is the way back in.
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T02:06:37.568Z'
semantic_inventory:
  - claim_key: CLAIM-8A754FE925DDC2F9
    claim_text: Removing a passkey, and signing out everywhere, cancel every unused enrollment link for a passkey of the owner's that a session issued, in the same transaction
    role: descriptive
    status: missing
    span:
      start: 0
      end: 159
    subjects:
      - identity.unused_links
  - claim_key: CLAIM-F79010C6FC8019A1
    claim_text: removing a passkey also cancels the viewer invitations that passkey signed, and the command line's links stay
    role: descriptive
    status: missing
    span:
      start: 161
      end: 270
    subjects:
      - identity.unused_links
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: ebb2bcb01a074412117842132a4bb4751e0daae6aca719b935a7c0cfe5d99932
logic_claims:
  - CLAIM-8A754FE925DDC2F9
  - CLAIM-F79010C6FC8019A1
id: REQ-identity-unused-links-end
type: req
---
Removing a passkey, and signing out everywhere, cancel every unused enrollment link for a passkey of the owner's that a session issued, in the same transaction; removing a passkey also cancels the viewer invitations that passkey signed, and the command line's links stay.

## Context

The second security review of approvals (2026-12-24) found that a link issued with a stolen session and one tap survived both, and let its holder back in for up to a day. An invitation lets nobody act as the owner, so it ends only with the passkey that signed it. The command line's link is issued outside any session and is the way back in.

## Source

> 1: removing a passkey, and signing out everywhere, cancel every unused owner link issued in a session, in the same transaction. Owner links are listed and can be cancelled like viewers' invitations, in the UI too.

Coordinator session's brief, 2026-12-24, after the second security review (finding 1). Which invitations end with a passkey is the agent's choice, which that brief left open.