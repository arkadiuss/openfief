---
title: No fief becomes active on a passkey that is gone
status: open
firmness: exploratory
tags:
  - fiefs
  - approvals
  - identity
semantic_text: The core must refuse to activate a fief once the passkey that signed its approval is removed or disabled, or once the owner took their approvals back as they signed out everywhere, and must have a removal of that passkey, and such a sign-out, wait while the activation is under way.
rationale: The approval is voided after the removal or the sign-out, and later when that fails, so for a while the fief alone doesn't show it. A fief that became active then would stay so. Signing out everywhere without taking the approvals back doesn't count.
origin:
  kind: agent
  ref: Coordinator session's brief after the security review of the voided approvals, 2026-12-25
  recorded_at: '2026-12-25T10:28:25.519Z'
semantic_inventory:
  - claim_key: CLAIM-FBF036B141632313
    claim_text: The core must refuse to activate a fief once the passkey that signed its approval is removed or disabled, or once the owner took their approvals back as they signed out everywhere, and must have a removal of that passkey, and such a sign-out, wait while the activation is under way
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 281
    subjects:
      - fiefs.activation_signer
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7e70381777ddb336e7e9d7281b4bf65670bf48357b4b73290b16a285414dc52f
logic_claims:
  - CLAIM-FBF036B141632313
id: REQ-fiefs-activation-signer
type: req
---
The core must refuse to activate a fief once the passkey that signed its approval is removed or disabled, or once the owner took their approvals back as they signed out everywhere, and must have a removal of that passkey, and such a sign-out, wait while the activation is under way.

## Context

The approval is voided after the removal or the sign-out, and later when that fails, so for a while the fief alone doesn't show it. A fief that became active then would stay so. Signing out everywhere without taking the approvals back doesn't count.

## Source

> in the activation's transaction, after the kills' and the fief's locks, take the row of the passkey that signed the approval FOR SHARE, as HoldPasskey does, and refuse when it is gone or disabled
>
> Not ApprovalStands: it also asks for the round, so a fief would be stuck after a sign-out.

Coordinator session's brief after the security review of the voided approvals, 2026-12-25; D-276.