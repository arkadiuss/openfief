---
title: An upgrade shows the settings change
status: open
firmness: exploratory
tags:
  - plugins
  - cli
  - gitops
semantic_text: openfief plugin upgrade must show which settings of the two signed config schemas are added, removed, changed in type or default, or newly required.
rationale: The author decided in D-308 item 2 that an upgrade shows how the plugin settings change.
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T00:56:35.000Z'
semantic_inventory:
  - claim_key: CLAIM-25C9959DC77FF6C6
    claim_text: openfief plugin upgrade must show which settings of the two signed config schemas are added, removed, changed in type or default, or newly required
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 147
    subjects:
      - plugin_setting.version_change
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 11fc7c09badda66198c848362ef1375197691f7e2db380339c23bb71e2dd91db
logic_claims:
  - CLAIM-25C9959DC77FF6C6
id: REQ-plugins-cli-upgrade-settings
type: req
---
openfief plugin upgrade must show which settings of the two signed config schemas are added, removed, changed in type or default, or newly required.

## Context

The author decided in D-308 item 2 that an upgrade shows how the plugin settings change.

## Source

docs/DESIGN.md, D-308.