---
title: The config is checked against the signed schema
status: open
firmness: exploratory
tags:
  - plugins
  - operator
  - gitops
semantic_text: The operator must check the config of a Plugin against the config schema of the signed manifest label of its image, whether or not the Plugin repeats that schema.
rationale: The author decided in D-308 item 3 that a Plugin need not repeat the schema and that the operator checks against the signed manifest.
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T01:14:45.000Z'
semantic_inventory:
  - claim_key: CLAIM-0EFF32035C2A29C7
    claim_text: The operator must check the config of a Plugin against the config schema of the signed manifest label of its image, whether or not the Plugin repeats that schema
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 161
    subjects:
      - signed_config_schema.check
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 77bb6cee28648ae4aa08147aedea3ce3e8f86b506659a7250e2deef6d9e9557b
logic_claims:
  - CLAIM-0EFF32035C2A29C7
id: REQ-plugins-signed-config-schema
type: req
---
The operator must check the config of a Plugin against the config schema of the signed manifest label of its image, whether or not the Plugin repeats that schema.

## Context

The author decided in D-308 item 3 that a Plugin need not repeat the schema and that the operator checks against the signed manifest.

## Source

docs/DESIGN.md, D-308.