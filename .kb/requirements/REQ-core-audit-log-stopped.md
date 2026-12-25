---
title: A stopped audit log stops new orders alone
status: open
firmness: exploratory
tags:
  - control-plane
  - audit
  - decision:D-248
semantic_text: While the audit log takes no entry or has let one wait for over a minute, the core refuses new intents and sends no new order, and goes on with fills and cancels.
rationale: The outbox keeps every entry meanwhile, so nothing is lost, but an agent would trade on while nobody can read what it does.
origin:
  kind: agent
  ref: Coordinator session's brief to enter the agents' trading in the audit log (D-250, criterion 8 of D-233), 2026-12-24
  recorded_at: '2026-12-24T20:17:23.441Z'
semantic_inventory:
  - claim_key: CLAIM-DF211F76A40CB38C
    claim_text: While the audit log takes no entry or has let one wait for over a minute, the core refuses new intents and sends no new order, and goes on with fills and cancels
    role: descriptive
    status: missing
    span:
      start: 0
      end: 161
    subjects:
      - core.audit_log_stopped
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: cf8a1d4ea15dd936c711140990b793055efd412ae76703a8c0fc965b75a2bbf8
logic_claims:
  - CLAIM-DF211F76A40CB38C
id: REQ-core-audit-log-stopped
type: req
---
While the audit log takes no entry or has let one wait for over a minute, the core refuses new intents and sends no new order, and goes on with fills and cancels.

## Context

The outbox keeps every entry meanwhile, so nothing is lost, but an agent would trade on while nobody can read what it does.

## Source

> **[D-248]** If the budget ledger, the rules, the audit log or the reconciliation state is unavailable or stale, the gateway rejects every new intent. Cancellations still go through.

docs/DESIGN.md, section 4, D-248 and the fourth criterion of D-233