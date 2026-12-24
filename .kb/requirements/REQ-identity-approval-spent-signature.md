---
title: The audit log says when the owner's signature was spent for nothing
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-250
  - audit
semantic_text: When the owner's good signature of an approval was spent and the approval not taken, the audit log must have an entry of the owner's that names the approval and the passkey, and must have none when the approval was kept or that can't be told.
rationale: The second security review of approvals (2026-12-24) found that a rule's refusal left no entry that named the passkey, and that an approval whose commit succeeded as the connection dropped could be logged as not taken.
origin:
  kind: agent
  ref: Coordinator session's brief after the second security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T04:41:11.205Z'
semantic_inventory:
  - claim_key: CLAIM-877BCE4C0D66C91F
    claim_text: When the owner's good signature of an approval was spent and the approval not taken, the audit log must have an entry of the owner's that names the approval and the passkey, and must have none when the approval was kept or that can't be told
    role: condition
    status: missing
    span:
      start: 0
      end: 241
    subjects:
      - approval.spent_signature
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 08a221fa7eb3584e97f5f98c8aab7191317dd06cd373c229809c20eeeaae00d8
logic_claims:
  - CLAIM-877BCE4C0D66C91F
id: REQ-identity-approval-spent-signature
type: req
---
When the owner's good signature of an approval was spent and the approval not taken, the audit log must have an entry of the owner's that names the approval and the passkey, and must have none when the approval was kept or that can't be told.

## Context

The second security review of approvals (2026-12-24) found that a rule's refusal left no entry that named the passkey, and that an approval whose commit succeeded as the connection dropped could be logged as not taken.

## Source

> Commit 3: 4 to 10, each as small as it can be.

Coordinator session's brief, 2026-12-24, after the second security review (finding 7).