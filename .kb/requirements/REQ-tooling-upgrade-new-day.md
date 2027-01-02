---
title: The upgrade comparison allows a new day only
status: open
firmness: exploratory
tags:
  - tooling
  - e2e
semantic_text: The upgrade comparison must compare what is stored of the days up to the first snapshot's newest day exactly, and may let only rows of later days be added, only in the derived valuation tables.
rationale: The core values each new day, so a run that crosses midnight failed on rows that no upgrade changed.
origin:
  kind: agent
  ref: test/e2e/snapshot_test.go, CI run 53210320954
  recorded_at: '2027-01-01T23:23:06.000Z'
semantic_inventory:
  - claim_key: CLAIM-F2D9E77D556D4E65
    claim_text: The upgrade comparison must compare what is stored of the days up to the first snapshot's newest day exactly, and may let only rows of later days be added, only in the derived valuation tables
    role: normative
    status: ontology_gap
    span:
      start: 0
      end: 192
    subjects:
      - upgrade comparison
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 800faba899b0bc627686673ffacb4c3f89da7e179809ea9eccefa0ae720d9ca0
logic_claims:
  - CLAIM-F2D9E77D556D4E65
id: REQ-tooling-upgrade-new-day
type: req
---
The upgrade comparison must compare what is stored of the days up to the first snapshot's newest day exactly, and may let only rows of later days be added, only in the derived valuation tables.

## Context

The core values each new day, so a run that crosses midnight failed on rows that no upgrade changed.

## Source

test/e2e/snapshot_test.go, CI run 53210320954.