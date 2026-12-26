---
title: A removed passkey voids the approval of a fief not yet active
status: open
firmness: exploratory
tags:
  - fiefs
  - approvals
  - identity
semantic_text: When the owner removes the passkey that signed the approval of a fief that is not yet active, the core must void that approval, unless the owner has approved the fief again since, and must keep trying until it does, without having the removal wait for it.
rationale: 'A lost or stolen passkey may have approved a fief the owner never saw. The removal may shut out a thief, so it waits for no fief: it commits with a note of what is to be voided. An active fief''s approval was acted on and stands, as do a changed lease, mode and reapproval.'
origin:
  kind: agent
  ref: Coordinator session's brief to have the removal of a passkey void the approvals of fiefs, 2026-12-25
  recorded_at: '2026-12-25T01:27:29.869Z'
semantic_inventory:
  - claim_key: CLAIM-8BD6673A8AE5C69C
    claim_text: When the owner removes the passkey that signed the approval of a fief that is not yet active, the core must void that approval, unless the owner has approved the fief again since, and must keep trying until it does, without having the removal wait for it
    role: condition
    status: missing
    span:
      start: 0
      end: 254
    subjects:
      - fiefs.signer_removed
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7fbef6fa543406fb5f6dca9547e1af8ceeae6faa4b7e463253cd6b52c1bee6ea
logic_claims:
  - CLAIM-8BD6673A8AE5C69C
id: REQ-fiefs-removed-passkey-voids
type: req
---
When the owner removes the passkey that signed the approval of a fief that is not yet active, the core must void that approval, unless the owner has approved the fief again since, and must keep trying until it does, without having the removal wait for it.

## Context

A lost or stolen passkey may have approved a fief the owner never saw. The removal may shut out a thief, so it waits for no fief: it commits with a note of what is to be voided. An active fief's approval was acted on and stands, as do a changed lease, mode and reapproval.

## Source

> Removing a passkey calls VoidApprovals (D-276).

Coordinator session's brief to have the removal of a passkey void the approvals of fiefs, 2026-12-25; D-276.