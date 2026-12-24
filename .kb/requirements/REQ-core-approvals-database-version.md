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
pair_reviews:
  - with: REQ-decision-d296-1-approvals-need-postgresql-17
    verdict: no_conflict
    separated_by: 'what the core does when approvals are configured on an older PostgreSQL, which is not to start, against: the author''s own words that approvals need version 17 and aren''t switched on below it; not starting is how the core refuses'
    claims:
      - claim_key: CLAIM-B8C935F43417B473
      - claim_key: CLAIM-29BFFE25228D6D8A
      - claim_key: CLAIM-86BB319CA6B438B8
    origin:
      kind: agent
      ref: 'The author''s answer to the coordinator, 2026-12-24: "Yes, don''t start", asked whether refusing to switch approvals on means that a core with approvals configured does not start on PostgreSQL older than 17'
      approved_by: author, 2026-12-24
---
The core must refuse to start with a kind of approval configured when its PostgreSQL is older than version 17.

## Context

Only from 17 on can the database end a transaction that goes on too long however busy the code holding it is (transaction_timeout). On an older one a broken context could hold an approval, and the records it locked, for longer. The coordinator session relayed that the author wants 17 or newer; the shipped clusters pin 18.

## Source

> PostgreSQL: approvals need 17 or newer.

Coordinator session's message, 2026-12-24.