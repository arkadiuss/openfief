---
title: An upgrade of a Git instance is confirmed apart
status: open
firmness: exploratory
tags:
  - plugins
  - cli
  - gitops
semantic_text: openfief plugin upgrade without --export must warn and ask a separate question before it changes an instance that Git applies.
rationale: What the CLI writes into a grant can stay there after Git drops it, and an owner without Git is not affected.
origin:
  kind: agent
  ref: docs/DESIGN.md, D-308
  recorded_at: '2027-01-02T01:24:37.000Z'
semantic_inventory:
  - claim_key: CLAIM-8A8EC2C44279F765
    claim_text: openfief plugin upgrade without --export must warn and ask a separate question before it changes an instance that Git applies
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 125
    subjects:
      - plugin_upgrade.applied_by_git
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 37164033202669bf427c913b07bcb3e3911b922690bee00272ff3512bcadd3d4
logic_claims:
  - CLAIM-8A8EC2C44279F765
id: REQ-plugins-cli-upgrade-in-git
type: req
---
openfief plugin upgrade without --export must warn and ask a separate question before it changes an instance that Git applies.

## Context

What the CLI writes into a grant can stay there after Git drops it, and an owner without Git is not affected.

## Source

docs/DESIGN.md, D-308.