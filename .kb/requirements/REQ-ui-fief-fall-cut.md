---
title: The fief pages cut a fall to two decimal places and never round it up
status: open
firmness: exploratory
tags:
  - fiefs
  - ui
  - decision:D-246
semantic_text: A page that shows how far a fief is below its peak beside its drawdown limit must cut the percentage to two decimal places and never round it up.
rationale: Seven decimals are hard to read, and a fall rounded up to the limit would say that a fief which still trades is at it. What the owner signs keeps every digit.
origin:
  kind: agent
  ref: Coordinator session's check of the demo's fief pages, which showed a fall with seven decimal places, under author decision D-246 in docs/DESIGN.md, 2027-01-01
  recorded_at: '2027-01-01T01:00:10.000Z'
semantic_inventory:
  - claim_key: CLAIM-1ADBA321ACA3A838
    claim_text: A page that shows how far a fief is below its peak beside its drawdown limit must cut the percentage to two decimal places and never round it up
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 144
    subjects:
      - ui.fall_decimal_places
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: d200a647d182ea1fbdb94dd8ea2e38204f0397190328c9bb75b2982eb78080df
logic_claims:
  - CLAIM-1ADBA321ACA3A838
id: REQ-ui-fief-fall-cut
type: req
---
A page that shows how far a fief is below its peak beside its drawdown limit must cut the percentage to two decimal places and never round it up.

## Context

Seven decimals are hard to read, and a fall rounded up to the limit would say that a fief which still trades is at it. What the owner signs keeps every digit.

## Source

Coordinator session's check of the demo's fief pages, which showed a fall with seven decimal places, under author decision D-246 in docs/DESIGN.md, 2027-01-01.