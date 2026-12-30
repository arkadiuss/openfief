---
title: The database OpenFief ships must log no failed statement and no row it failed on.
status: open
firmness: exploratory
tags:
  - privacy
semantic_text: The database OpenFief ships must log no failed statement and no row it failed on.
rationale: PostgreSQL's defaults log the row a statement failed on, so a holding would reach the cluster's logs (GR-12). The level log leaves errors out and keeps the server's own messages, which fatal would leave out too.
origin:
  kind: agent
  ref: Author decision D-309 in section 3.5 of docs/DESIGN.md, from the author's answer about the database's log of 2026-12-29
  recorded_at: '2026-12-29T18:43:10.000Z'
semantic_inventory:
  - claim_key: CLAIM-3AB800BAC1B88C16
    claim_text: The database OpenFief ships must log no failed statement and no row it failed on
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 80
    subjects:
      - deploy.database_log
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 966f7c5e7cac1c935740c8a287ead9f19279dcaae979b1ab970b8b32015aeae6
logic_claims:
  - CLAIM-3AB800BAC1B88C16
id: REQ-deploy-database-log-no-row
type: req
---
The database OpenFief ships must log no failed statement and no row it failed on.

## Context

PostgreSQL's defaults log the row a statement failed on, so a holding would reach the cluster's logs (GR-12). The level log leaves errors out and keeps the server's own messages, which fatal would leave out too.

## Source

Author decision D-309 in section 3.5 of docs/DESIGN.md, from the author's answer about the database's log of 2026-12-29.