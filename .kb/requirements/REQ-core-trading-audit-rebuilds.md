---
title: The audit log alone rebuilds the agents' trading
status: open
firmness: exploratory
tags:
  - control-plane
  - audit
  - decision:D-250
  - decision:D-233
semantic_text: The audit log alone tells for each intent the decision of the rules, the owner's approval, the order and every fill.
rationale: The first milestone's eighth criterion asks for it, and an owner who reads the log should need no other table to follow what happened.
origin:
  kind: agent
  ref: Coordinator session's brief to enter the agents' trading in the audit log (D-250, criterion 8 of D-233), 2026-12-24
  recorded_at: '2026-12-24T20:54:24.093Z'
semantic_inventory:
  - claim_key: CLAIM-01FA581D015E974C
    claim_text: The audit log alone tells for each intent the decision of the rules, the owner's approval, the order and every fill
    role: descriptive
    status: missing
    span:
      start: 0
      end: 115
    subjects:
      - core.trading_rebuilt_from_log
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: c1064769ba558679bfed1f4cdf5d00dfe86d1c931f6f891bef3c86b0b92a0b5e
logic_claims:
  - CLAIM-01FA581D015E974C
id: REQ-core-trading-audit-rebuilds
type: req
---
The audit log alone tells for each intent the decision of the rules, the owner's approval, the order and every fill.

## Context

The first milestone's eighth criterion asks for it, and an owner who reads the log should need no other table to follow what happened.

## Source

> **[D-250]** Every intent, policy decision, approval, order, fill, lease change, mode change and kill enters the audit log (D-211) in the same transaction as the change itself, naming its records by ID with the thesis version and, where known, the model behind it; amounts stay in the records the entries name.

docs/DESIGN.md, section 4, D-250 and D-233