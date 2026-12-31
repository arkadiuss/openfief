---
title: After a bond lot is added the form stays open for the next one and says that the lot is being valued
status: open
firmness: exploratory
tags:
  - ui
  - decision:D-315
origin:
  kind: agent
  ref: Author decisions D-315 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31
  recorded_at: '2026-12-31T13:35:44.477Z'
semantic_text: After the owner adds a bond lot, the form stays open for the next one and keeps the purchase date, unless they chose to finish; the page names what was added only from the ledger; a bond lot without a value is marked as being valued, or as waiting for an index reading, which the page names; the page promises that reading with a sync only while the connector is loading its history.
rationale: The author's first install had several lots to enter, and nothing said whether one was taken in or when it would count.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 65e0f486e62b632575e4cf2a6ba4c9b5440243555ab37ce741c5ecfccdb2a229
semantic_inventory:
  - claim_key: CLAIM-72B5CB918C57FC45
    claim_text: After the owner adds a bond lot, the form stays open for the next one and keeps the purchase date, unless they chose to finish
    role: exception
    status: ontology_gap
    span:
      start: 0
      end: 126
    subjects:
      - ui.bond_lots_in_a_row
  - claim_key: CLAIM-F2D3655CFB8C05C6
    claim_text: the page names what was added only from the ledger
    role: descriptive
    status: missing
    span:
      start: 128
      end: 178
    subjects:
      - ui.bond_lots_in_a_row
  - claim_key: CLAIM-6BC417DE93EB262E
    claim_text: a bond lot without a value is marked as being valued, or as waiting for an index reading, which the page names
    role: descriptive
    status: missing
    span:
      start: 180
      end: 290
    subjects:
      - ui.bond_lots_in_a_row
  - claim_key: CLAIM-19EB3B38FEACC8CE
    claim_text: the page promises that reading with a sync only while the connector is loading its history
    role: descriptive
    status: missing
    span:
      start: 292
      end: 382
    subjects:
      - ui.bond_lots_in_a_row
logic_claims:
  - CLAIM-72B5CB918C57FC45
  - CLAIM-F2D3655CFB8C05C6
  - CLAIM-6BC417DE93EB262E
  - CLAIM-19EB3B38FEACC8CE
id: REQ-ui-bond-lots-in-a-row
type: req
---
After the owner adds a bond lot, the form stays open for the next one and keeps the purchase date, unless they chose to finish; the page names what was added only from the ledger; a bond lot without a value is marked as being valued, or as waiting for an index reading, which the page names; the page promises that reading with a sync only while the connector is loading its history.

## Context

The author's first install had several lots to enter, and nothing said whether one was taken in or when it would count. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-315 and D-317 in section 4 of docs/DESIGN.md, docs/dev/guidance.md and the coordinator session's brief on lot entry, 2026-12-31.