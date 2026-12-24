---
title: An approval is used only when the audit log has its entry
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
semantic_text: The core must make a change with an approval only when the request began open and the audit log holds the entry of the owner approving it, in the same session and with the same passkey.
rationale: A signature that verifies shows that some key signed, not whose key. The entry is written only by the step that checked the key against the owner's passkeys, and the log's chain (D-250) shows one added by hand.
origin:
  kind: agent
  ref: Independent review of the approvals at 7d5000fb and the coordinator session's brief for its findings, 2026-12-23
  recorded_at: '2026-12-23T19:48:01.717Z'
semantic_inventory:
  - claim_key: CLAIM-90D38DA8ECA72F00
    claim_text: The core must make a change with an approval only when the request began open and the audit log holds the entry of the owner approving it, in the same session and with the same passkey
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 184
    subjects:
      - approval.origin
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 698b8c745b930c7218d663f7524640f0fdc569ee6625d04c3d9ca264ed4add28
logic_claims:
  - CLAIM-90D38DA8ECA72F00
id: REQ-identity-approval-entered-before-use
type: req
---
The core must make a change with an approval only when the request began open and the audit log holds the entry of the owner approving it, in the same session and with the same passkey.

## Context

A signature that verifies shows that some key signed, not whose key. The entry is written only by the step that checked the key against the owner's passkeys, and the log's chain (D-250) shows one added by hand.

## Source

> Approvals happen in the built-in UI, in an owner session, with a passkey signature (D-26) bound to the hash of the exact intent or change.

D-244, docs/DESIGN.md.