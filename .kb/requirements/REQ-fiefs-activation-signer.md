---
title: No fief becomes active on a passkey that is gone
status: open
firmness: exploratory
tags:
  - fiefs
  - approvals
  - identity
semantic_text: The core must refuse to activate a fief once the passkey that signed its approval is removed or disabled, and must have a removal of that passkey wait while the activation is under way.
rationale: The approval is voided after the removal, and later when that fails, so for a while the fief alone doesn't show that the passkey is gone. A fief that became active then would stay so. Signing out everywhere doesn't count, since the approval was used and the fief could be neither activated nor approved again.
origin:
  kind: agent
  ref: Coordinator session's brief after the security review of the voided approvals, 2026-12-25
  recorded_at: '2026-12-25T10:28:25.519Z'
semantic_inventory:
  - claim_key: CLAIM-1AB547F915D53606
    claim_text: The core must refuse to activate a fief once the passkey that signed its approval is removed or disabled, and must have a removal of that passkey wait while the activation is under way
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 184
    subjects:
      - fiefs.activation_signer
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d9af8da860efb91c1c015f6506ae5d430f83b09925a2a9ad7945477e354dd3d7
logic_claims:
  - CLAIM-1AB547F915D53606
id: REQ-fiefs-activation-signer
type: req
---
The core must refuse to activate a fief once the passkey that signed its approval is removed or disabled, and must have a removal of that passkey wait while the activation is under way.

## Context

The approval is voided after the removal, and later when that fails, so for a while the fief alone doesn't show that the passkey is gone. A fief that became active then would stay so. Signing out everywhere doesn't count, since the approval was used and the fief could be neither activated nor approved again.

## Source

> in the activation's transaction, after the kills' and the fief's locks, take the row of the passkey that signed the approval FOR SHARE, as HoldPasskey does, and refuse when it is gone or disabled
>
> Not ApprovalStands: it also asks for the round, so a fief would be stuck after a sign-out.

Coordinator session's brief after the security review of the voided approvals, 2026-12-25; D-276.