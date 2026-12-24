---
title: The owner can list the unused enrollment links that a session issued for a passkey of theirs, each with the passkey that signed it, and cancel one.
status: open
firmness: exploratory
tags:
  - identity
  - passkeys
semantic_text: The owner can list the unused enrollment links that a session issued for a passkey of theirs, each with the passkey that signed it, and cancel one.
rationale: The second security review of approvals (2026-12-24) found that the owner could see and cancel viewers' invitations but not the links that let someone act as them.
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T02:28:33.582Z'
semantic_inventory:
  - claim_key: CLAIM-E3FF9F2C47FA07D4
    claim_text: The owner can list the unused enrollment links that a session issued for a passkey of theirs, each with the passkey that signed it, and cancel one
    role: descriptive
    status: missing
    span:
      start: 0
      end: 146
    subjects:
      - identity.unused_links_list
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 58ec3faa7c85046c0448a4d6677eb5217935a831900bb543f425465171cb2437
logic_claims:
  - CLAIM-E3FF9F2C47FA07D4
id: REQ-identity-unused-links-listed
type: req
---
The owner can list the unused enrollment links that a session issued for a passkey of theirs, each with the passkey that signed it, and cancel one.

## Context

The second security review of approvals (2026-12-24) found that the owner could see and cancel viewers' invitations but not the links that let someone act as them.

## Source

> 1: removing a passkey, and signing out everywhere, cancel every unused owner link issued in a session, in the same transaction. Owner links are listed and can be cancelled like viewers' invitations, in the UI too.
>
> Record who signed a link

Coordinator session's brief, 2026-12-24, after the second security review (finding 1). Which invitations end with a passkey is the agent's choice, which that brief left open.