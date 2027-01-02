---
title: An upgrade shows what it approves again
status: open
firmness: exploratory
tags:
  - plugins
  - cli
  - gitops
semantic_text: openfief plugin upgrade must show what the new PluginGrant approves that the installed PluginGrant does not.
rationale: A permission the owner took from the installed grant is approved again by the new one, which the diff of the two manifests does not show.
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T00:56:35.000Z'
semantic_inventory:
  - claim_key: CLAIM-33E827B96AE5E44F
    claim_text: openfief plugin upgrade must show what the new PluginGrant approves that the installed PluginGrant does not
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 107
    subjects:
      - plugin_regrant.upgrade
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 2eee99a1ebdbcd9d4448c39ca96014be5493c224f967aaaa14761bacff938d70
logic_claims:
  - CLAIM-33E827B96AE5E44F
id: REQ-plugins-cli-upgrade-regrant
type: req
---
openfief plugin upgrade must show what the new PluginGrant approves that the installed PluginGrant does not.

## Context

A permission the owner took from the installed grant is approved again by the new one, which the diff of the two manifests does not show.

## Source

docs/DESIGN.md, D-308.