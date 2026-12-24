---
title: 'The owner''s own sale is sent whenever the ledger and the audit log can record it: stale reconciliation and missing rules don''t hold it back.'
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-287#3
origin:
  kind: import
  ref: design-decisions:D-287#3
  approved_by: author, 2026-12-24
  recorded_at: '2026-12-24T10:29:56.000Z'
approved_by: author, 2026-12-24
semantic_text: 'The owner''s own sale is sent whenever the ledger and the audit log can record it: stale reconciliation and missing rules don''t hold it back.'
semantic_inventory:
  - claim_key: CLAIM-E71B588D6F406CF3
    claim_text: 'The owner''s own sale is sent whenever the ledger and the audit log can record it: stale reconciliation and missing rules don''t hold it back'
    role: descriptive
    status: missing
    span:
      start: 0
      end: 139
    subjects:
      - execution.owner_sale_waits
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7d06b5e0fbdc86f8c3f5918612936d58d193e1ab6940038a3fee74cdff50f97e
logic_claims:
  - CLAIM-E71B588D6F406CF3
id: REQ-decision-d287-3-owners-sale-waits-for-ledger-and-audit-only
type: req
---
The owner's own sale is sent whenever the ledger and the audit log can record it: stale reconciliation and missing rules don't hold it back.

## Context

Reason not stated beyond the decision's own text.

## Source

> The owner's own sale (D-271) is sent whenever the ledger and the audit log can record it: stale reconciliation and missing rules don't hold it back, since it only takes risk off.

docs/DESIGN.md, D-287.