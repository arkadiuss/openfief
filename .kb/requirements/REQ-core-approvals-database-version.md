---
title: Approvals need PostgreSQL 17 or newer
status: open
firmness: exploratory
tags:
  - approvals
  - decision:D-244
semantic_text: The core must refuse to start with a kind of approval configured when its PostgreSQL is older than version 17.
rationale: Only from 17 on can the database end a transaction that goes on too long however busy the code holding it is (transaction_timeout). On an older one a broken context could hold an approval, and the records it locked, for longer. The coordinator session relayed that the author wants 17 or newer; the shipped clusters pin 18.
origin:
  kind: agent
  ref: Coordinator session's brief after the third security review of approvals, decisions D-183, D-244 and D-276, docs/DESIGN.md, 2026-12-24
  recorded_at: '2026-12-24T07:16:29.645Z'
semantic_inventory:
  - claim_key: CLAIM-B8C935F43417B473
    claim_text: The core must refuse to start with a kind of approval configured when its PostgreSQL is older than version 17
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 109
    subjects:
      - approval.database_version
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2515d0d2b3226643eaef8ad8c9bbf461f25bc019f4bdce917b4aed6697058cd4
logic_claims:
  - CLAIM-B8C935F43417B473
id: REQ-core-approvals-database-version
type: req
---
The core must refuse to start with a kind of approval configured when its PostgreSQL is older than version 17.

## Context

Only from 17 on can the database end a transaction that goes on too long however busy the code holding it is (transaction_timeout). On an older one a broken context could hold an approval, and the records it locked, for longer. The coordinator session relayed that the author wants 17 or newer; the shipped clusters pin 18.

## Source

> PostgreSQL: approvals need 17 or newer.

Coordinator session's message, 2026-12-24.