---
title: An upgrade finds a renamed plugin's versions under both names
status: open
firmness: exploratory
tags:
  - plugins
semantic_text: An upgrade by version must find a plugin that the catalog renamed under both of its names.
rationale: D-318 renamed the treasury bond connector, and the catalog keeps every release's entries (D-90), so its versions are listed under two names. An instance keeps its own name through an upgrade.
origin:
  kind: agent
  ref: docs/DESIGN.md, D-318
  recorded_at: '2027-01-01T10:02:32.000Z'
semantic_inventory:
  - claim_key: CLAIM-4F6CCE392A9F1F42
    claim_text: An upgrade by version must find a plugin that the catalog renamed under both of its names
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 89
    subjects:
      - plugins.two_catalog_names
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: fef387b4892bb84eda5c46f89b0d820cedc4dbd9410ecfc5931a561ca7e77c64
logic_claims:
  - CLAIM-4F6CCE392A9F1F42
id: REQ-plugins-upgrade-across-a-rename
type: req
---
An upgrade by version must find a plugin that the catalog renamed under both of its names.

## Context

D-318 renamed the treasury bond connector, and the catalog keeps every release's entries (D-90), so its versions are listed under two names. An instance keeps its own name through an upgrade.

## Source

docs/DESIGN.md, D-318.