---
title: An institution named by its earlier ID is read as the one it is today
status: open
firmness: exploratory
tags:
  - ingest
  - plugins
semantic_text: The core must read the treasury bond registry's earlier ID, wherever a plugin's declarations, a delivery or a new account names it, as pl-treasury-bonds.
rationale: D-318 renamed the institution. An owner upgrades the core first and the connector later, and the connector of the earlier release still names the earlier ID in its signed manifest, its grant and its deliveries; refusing those would stop a bond account's syncs in between. The transaction keys keep their prefix, so nothing is booked twice.
origin:
  kind: agent
  ref: docs/DESIGN.md, D-318
  recorded_at: '2027-01-01T10:02:32.000Z'
semantic_inventory:
  - claim_key: CLAIM-9C0BD600F9F3C282
    claim_text: The core must read the treasury bond registry's earlier ID, wherever a plugin's declarations, a delivery or a new account names it, as pl-treasury-bonds
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 152
    subjects:
      - ingest.renamed_institution
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d207b1c6820712dfb97fbb9a5fd0fb7d2e950566350ebad6484bce23d19ddff3
logic_claims:
  - CLAIM-9C0BD600F9F3C282
id: REQ-ingest-renamed-institution-read-as-current
type: req
---
The core must read the treasury bond registry's earlier ID, wherever a plugin's declarations, a delivery or a new account names it, as pl-treasury-bonds.

## Context

D-318 renamed the institution. An owner upgrades the core first and the connector later, and the connector of the earlier release still names the earlier ID in its signed manifest, its grant and its deliveries; refusing those would stop a bond account's syncs in between. The transaction keys keep their prefix, so nothing is booked twice.

## Source

docs/DESIGN.md, D-318.