---
title: A narrowed plugin grant ends the remembered token
status: open
firmness: exploratory
tags:
  - identity
  - plugins
  - security
semantic_text: Once the grant of a plugin is narrowed or taken back, the core must review the plugin's token again at its next call, without asking the cluster for any other call.
rationale: The review of a plugin's token was remembered for five minutes by the Plugin's UID alone, so a narrowed view plugin kept its old rights until then. Found in the alpha.4 reviews.
origin:
  kind: agent
  ref: docs/DESIGN.md, D-46
  recorded_at: '2027-01-02T05:46:52.000Z'
semantic_inventory:
  - claim_key: CLAIM-08105BDB34ACF2A2
    claim_text: Once the grant of a plugin is narrowed or taken back, the core must review the plugin's token again at its next call, without asking the cluster for any other call
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 163
    subjects:
      - core.remembered_plugin_review
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: e496553129c18410cd3edb52fd6be11e9107471e098ebd732576479dd36c6aec
logic_claims:
  - CLAIM-08105BDB34ACF2A2
id: REQ-identity-narrowed-plugin-grant-reviewed-again
type: req
---
Once the grant of a plugin is narrowed or taken back, the core must review the plugin's token again at its next call, without asking the cluster for any other call.

## Context

The review of a plugin's token was remembered for five minutes by the Plugin's UID alone, so a narrowed view plugin kept its old rights until then. Found in the alpha.4 reviews.

## Source

docs/DESIGN.md, D-46.