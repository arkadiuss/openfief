---
title: The first rule set of a fief has an entry of its own
status: open
firmness: exploratory
tags:
  - control-plane
  - audit
  - decision:D-250
semantic_text: The approval of a fief with its first rule set has two audit entries on the same approval, one of the approval and one of the rules.
rationale: Later changes of the rules have an entry, so the log would otherwise hide that the first set came with the approval.
origin:
  kind: agent
  ref: Coordinator session's review of the trading audit, 2026-12-25
  recorded_at: '2026-12-26T01:25:00.641Z'
semantic_inventory:
  - claim_key: CLAIM-17EEFC4F68B7D9BA
    claim_text: The approval of a fief with its first rule set has two audit entries on the same approval, one of the approval and one of the rules
    role: descriptive
    status: missing
    span:
      start: 0
      end: 131
    subjects:
      - core.first_rule_set_entry
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d99804dfc1311249ba6799c2d3a78c63c28179148531ebae0ab41c91f7abee1e
logic_claims:
  - CLAIM-17EEFC4F68B7D9BA
id: REQ-core-trading-audit-first-rules
type: req
---
The approval of a fief with its first rule set has two audit entries on the same approval, one of the approval and one of the rules.

## Context

Later changes of the rules have an entry, so the log would otherwise hide that the first set came with the approval.

## Source

> **[D-250]** Every intent, policy decision, approval, order, fill, lease change, mode change and kill enters the audit log (D-211) in the same transaction as the change itself

docs/DESIGN.md, D-250, with the coordinator session's review of 2026-12-25.