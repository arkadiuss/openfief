---
title: One condition says whether the asked version runs
status: open
firmness: exploratory
tags:
  - plugins
  - operator
  - gitops
semantic_text: A Plugin must have the condition UpToDate with status True only while the version the Plugin asks for is the one that runs.
rationale: The author decided D-308 item 8, so that a refused upgrade shows while the old version stays ready.
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T01:55:45.000Z'
semantic_inventory:
  - claim_key: CLAIM-5E8413010C36152E
    claim_text: A Plugin must have the condition UpToDate with status True only while the version the Plugin asks for is the one that runs
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 122
    subjects:
      - plugin_up_to_date.condition
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 45ceb0bc2c64146b6444f4135dfda9d7f532b3ee1db1f6edc979cbb8f6480900
logic_claims:
  - CLAIM-5E8413010C36152E
id: REQ-plugins-up-to-date
type: req
---
A Plugin must have the condition UpToDate with status True only while the version the Plugin asks for is the one that runs.

## Context

The author decided D-308 item 8, so that a refused upgrade shows while the old version stays ready.

## Source

docs/DESIGN.md, D-308.