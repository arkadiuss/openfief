---
title: '--export, with --print as its older name'
status: open
firmness: exploratory
tags:
  - plugins
  - cli
  - gitops
semantic_text: The openfief CLI must accept --export wherever it accepts --print, and openfief plugin upgrade --export must write the new Plugin and PluginGrant as YAML without changing anything in the cluster.
rationale: The author decided --export as the name in D-308 items 1 and 2, with --print kept working.
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T00:56:35.000Z'
semantic_inventory:
  - claim_key: CLAIM-5AC5D296CC4C73A9
    claim_text: The openfief CLI must accept --export wherever it accepts --print
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 65
    subjects:
      - plugin_export.flag
  - claim_key: CLAIM-4F702AB562295167
    claim_text: openfief plugin upgrade --export must write the new Plugin and PluginGrant as YAML without changing anything in the cluster
    role: normative
    status: ontology_gap
    span:
      start: 71
      end: 194
    subjects:
      - plugin_export.flag
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 85f6f6b0e3561fb474bbbd47f97d9352e935c3af5235b620f0ee025dad13564f
logic_claims:
  - CLAIM-5AC5D296CC4C73A9
  - CLAIM-4F702AB562295167
id: REQ-plugins-cli-export
type: req
---
The openfief CLI must accept --export wherever it accepts --print, and openfief plugin upgrade --export must write the new Plugin and PluginGrant as YAML without changing anything in the cluster.

## Context

The author decided --export as the name in D-308 items 1 and 2, with --print kept working.

## Source

docs/DESIGN.md, D-308.