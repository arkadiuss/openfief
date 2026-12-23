---
title: The audit log has each step of an approval, by ID
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
  - audit
  - decision:D-250
semantic_text: Each request, approval, denial, use, expiry, supersession and withdrawal of an approval must be entered in the audit log in the transaction of the step, naming the approval by ID and, for an approval, the passkey, and never its content.
rationale: D-250 enters every approval in the log in the transaction of the change, with no amounts; an approval's content may hold one, so the log names only the record. A refused signature is entered too, like a refused sign-in.
origin:
  kind: agent
  ref: Author decision D-244, docs/DESIGN.md, with the coordinator session's brief for approvals, 2026-12-23
  recorded_at: '2026-12-23T17:32:59.259Z'
semantic_inventory:
  - claim_key: CLAIM-5575C76095E559CD
    claim_text: Each request, approval, denial, use, expiry, supersession and withdrawal of an approval must be entered in the audit log in the transaction of the step, naming the approval by ID and, for an approval, the passkey, and never its content
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 235
    subjects:
      - approval.audit_entries
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c1487db896ac20023f486b14f7f57783f5d9782c6f1b6f535ce096167b74d273
logic_claims:
  - CLAIM-5575C76095E559CD
id: REQ-identity-approval-audited
type: req
---
Each request, approval, denial, use, expiry, supersession and withdrawal of an approval must be entered in the audit log in the transaction of the step, naming the approval by ID and, for an approval, the passkey, and never its content.

## Context

D-250 enters every approval in the log in the transaction of the change, with no amounts; an approval's content may hold one, so the log names only the record. A refused signature is entered too, like a refused sign-in.

## Source

> Every intent, policy decision, approval, order, fill, lease change, mode change and kill enters the audit log (D-211) in the same transaction as the change itself, naming its records by ID with the thesis version and, where known, the model behind it; amounts stay in the records the entries name.

D-250, docs/DESIGN.md.