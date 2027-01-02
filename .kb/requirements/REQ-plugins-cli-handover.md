---
title: A handover removes only what the CLI alone wrote
status: open
firmness: exploratory
tags:
  - plugins
  - cli
  - gitops
semantic_text: openfief plugin handover must remove only what the openfief command line alone holds, only after the owner confirms, and only when Git has applied both the Plugin and the PluginGrant.
rationale: The author decided in D-308 item 4 that a permission deleted in Git is removed also when the CLI wrote it.
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T01:24:37.000Z'
semantic_inventory:
  - claim_key: CLAIM-7D2789045BA826C3
    claim_text: openfief plugin handover must remove only what the openfief command line alone holds, only after the owner confirms, and only when Git has applied both the Plugin and the PluginGrant
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 182
    subjects:
      - plugin_handover.cli_ownership
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2db3c0b9865d5acc44c7f42086cc3d83926b1a67c2c7fda8f2ef0cf197a4b729
logic_claims:
  - CLAIM-7D2789045BA826C3
id: REQ-plugins-cli-handover
type: req
---
openfief plugin handover must remove only what the openfief command line alone holds, only after the owner confirms, and only when Git has applied both the Plugin and the PluginGrant.

## Context

The author decided in D-308 item 4 that a permission deleted in Git is removed also when the CLI wrote it.

## Source

docs/DESIGN.md, D-308.