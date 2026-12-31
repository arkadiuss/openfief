---
title: A feature that nothing runs yet can't be turned on
status: closed
firmness: exploratory
tags:
  - models
  - agents
  - decision:D-212
semantic_text: The core must refuse to turn on the toggle of a feature that nothing in it runs yet, and must let it be turned off.
rationale: A stored "on" would start the feature with the release that builds it, without the owner asking for it then.
origin:
  kind: agent
  ref: The security review's note on the Agents toggle, 2026-12-24
  recorded_at: '2026-12-25T15:37:29.951Z'
semantic_inventory:
  - claim_key: CLAIM-E9428BDD429634CD
    claim_text: The core must refuse to turn on the toggle of a feature that nothing in it runs yet, and must let it be turned off
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 114
    subjects:
      - models.unbuilt_feature
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 7b2e7edccf39216f9b8d67033e8f9a6c313cdb7e0200897738b4babe298736af
logic_claims:
  - CLAIM-E9428BDD429634CD
id: REQ-models-unbuilt-feature-off
type: req
---
The core must refuse to turn on the toggle of a feature that nothing in it runs yet, and must let it be turned off.

## Context

A stored "on" would start the feature with the release that builds it, without the owner asking for it then.

## Source

The security review's note, relayed by the coordinator session, 2026-12-24, on D-212, docs/DESIGN.md: a toggle turned on while nothing runs agents would take effect with the release that does.