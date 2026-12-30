---
title: An account's lots tab must list the lots open today unless the reader picked a date.
status: open
firmness: exploratory
tags:
  - ui
semantic_text: An account's lots tab must list the lots open today unless the reader picked a date.
rationale: 'This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change. The valued-through date can be years old while an input is missing, and the owner must see every lot to delete one entered by mistake (D-100).'
origin:
  kind: agent
  ref: 'The author''s report of 2026-12-29 on the first real deployment: lots bought after the valued-through date were invisible and couldn''t be deleted; D-100 in docs/DESIGN.md'
  recorded_at: '2026-12-29T22:26:04.000Z'
semantic_inventory:
  - claim_key: CLAIM-53769482299C65A2
    claim_text: An account's lots tab must list the lots open today unless the reader picked a date
    role: exception
    status: ontology_gap
    span:
      start: 0
      end: 83
    subjects:
      - ui.lots_tab_day
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: a105bd15acbd141be81296f82b0414c84ce572cb14d89223cd66999529a00f91
logic_claims:
  - CLAIM-53769482299C65A2
id: REQ-ui-lots-open-today
type: req
---
An account's lots tab must list the lots open today unless the reader picked a date.

## Context

This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change. The valued-through date can be years old while an input is missing, and the owner must see every lot to delete one entered by mistake (D-100).

## Source

The author's report of 2026-12-29 on the first real deployment: lots bought after the valued-through date were invisible and couldn't be deleted; D-100 in docs/DESIGN.md.