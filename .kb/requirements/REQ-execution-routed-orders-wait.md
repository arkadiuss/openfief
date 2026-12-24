---
title: A routed order waits while something is unavailable
status: open
firmness: exploratory
tags:
  - control-plane
  - decision:D-248
semantic_text: While the ledger can't store it or the audit log can take no entry no order is sent, and while its fief's reconciliation is stale no order of an agent's is; the order stays routed and is sent once the gateway recovers, unless its intent has expired, was withdrawn or a kill stands over its fief, and the owner's own sale waits for the ledger and the audit log alone.
rationale: What an intent was checked against may not hold once something was unavailable, and nothing may trade unrecorded; the owner's sale only sheds risk.
origin:
  kind: agent
  ref: Coordinator session's brief for the order gateway, fifth round, after the author approved the wording of D-282, D-286 and D-287, 2026-12-24
  recorded_at: '2026-12-24T08:18:56.237Z'
semantic_inventory:
  - claim_key: CLAIM-68374644959F514D
    claim_text: While the ledger can't store it or the audit log can take no entry no order is sent, and while its fief's reconciliation is stale no order of an agent's is
    role: normative
    status: missing
    span:
      start: 0
      end: 155
    subjects:
      - execution.held_orders
  - claim_key: CLAIM-20A45632C48AB922
    claim_text: the order stays routed and is sent once the gateway recovers, unless its intent has expired, was withdrawn or a kill stands over its fief, and the owner's own sale waits for the ledger and the audit log alone
    role: exception
    status: ontology_gap
    span:
      start: 157
      end: 365
    subjects:
      - execution.held_orders
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e028611ef07d4a36e10af9ec3cdc5907c1fc118e7021522b967a8d1e264b3b9f
logic_claims:
  - CLAIM-68374644959F514D
  - CLAIM-20A45632C48AB922
id: REQ-execution-routed-orders-wait
type: req
---
While the ledger can't store it or the audit log can take no entry no order is sent, and while its fief's reconciliation is stale no order of an agent's is; the order stays routed and is sent once the gateway recovers, unless its intent has expired, was withdrawn or a kill stands over its fief, and the owner's own sale waits for the ledger and the audit log alone.

## Context

What an intent was checked against may not hold once something was unavailable, and nothing may trade unrecorded; the owner's sale only sheds risk.

## Source

> When the gateway recovers the order is sent, unless its intent has expired or a kill stands, which end it as they would any routed order (D-249).

The author's decision on orders that wait, 2026-12-24, given in the coordinator session's brief.