---
title: If the budget ledger, the rules, the audit log or the reconciliation state is unavailable or stale, the gateway rejects every new intent, and holds orders not yet sent.
status: open
firmness: firm
required_evidence: asserted
text_ref: design-decisions:D-248#1
origin:
  kind: import
  ref: design-decisions:D-248#1
  approved_by: author, 2026-12-24
  recorded_at: '2026-12-24T10:29:56.000Z'
approved_by: author, 2026-12-24
semantic_text: If the budget ledger, the rules, the audit log or the reconciliation state is unavailable or stale, the gateway rejects every new intent, and holds orders not yet sent.
semantic_inventory:
  - claim_key: CLAIM-1094332AFB6129D3
    claim_text: If the budget ledger, the rules, the audit log or the reconciliation state is unavailable or stale, the gateway rejects every new intent, and holds orders not yet sent
    role: condition
    status: missing
    span:
      start: 0
      end: 167
    subjects:
      - execution.failing_closed
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 05b7335f35bb90fd8e7194db3e084d20ca3081e82d05c3a641251f25564c0cec
logic_claims:
  - CLAIM-1094332AFB6129D3
id: REQ-decision-d248-1-gateway-fails-closed
type: req
---
If the budget ledger, the rules, the audit log or the reconciliation state is unavailable or stale, the gateway rejects every new intent, and holds orders not yet sent.

## Context

Reason not stated beyond the decision's own text.

## Source

> If the budget ledger, the rules, the audit log or the reconciliation state is unavailable or stale, the gateway rejects every new intent, and holds orders not yet sent (D-287).

docs/DESIGN.md, D-248.